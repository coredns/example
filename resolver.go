// Package example is a CoreDNS plugin that prints "example" to stdout on every packet received.
//
// It serves as an example CoreDNS plugin with numerous code comments.
package resolver

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/coredns/coredns/plugin"
	//"github.com/coredns/coredns/plugin/metrics"
	clog "github.com/coredns/coredns/plugin/pkg/log"

	"github.com/miekg/dns"
	"github.com/mr-torgue/resolver-lib"
	"github.com/mr-torgue/resolver-lib/dnssec"
)

// Define log to be a logger with the plugin name in it. This way we can just use log.Info and
// friends to log.
var log = clog.NewWithPlugin("resolver")

// Example is an example plugin to show how to write a plugin.
type Resolver struct {
	R       *resolver.Resolver
	Next    plugin.Handler
	DNSSEC  bool
	udpsize uint16

	// queryTimeout bounds the time spent resolving a single client query. 0 means no bound.
	queryTimeout time.Duration
}

// ServeDNS implements the plugin.Handler interface. This method gets called when example is used
// in a Server.
func (e Resolver) ServeDNS(ctx context.Context, w dns.ResponseWriter, r *dns.Msg) (int, error) {
	log.Debugf("Received query: %s\n", r.String())

	// return an error if question is empty or non-existing
	if r == nil || len(r.Question) == 0 {
		return dns.RcodeFormatError, nil
	}

	// we don't recurse if RD is not set
	if !r.RecursionDesired {
		return plugin.NextOrFailure(e.Name(), e.Next, ctx, w, r)
	}

	// create a new question
	qmsg := new(dns.Msg)
	qmsg.SetQuestion(dns.CanonicalName(r.Question[0].Name), r.Question[0].Qtype)
	if e.DNSSEC {
		qmsg.SetEdns0(e.udpsize, true)
	} else {
		qmsg.SetEdns0(e.udpsize, false)
	}
	qmsg.CheckingDisabled = r.CheckingDisabled // if the client does not want to verify, we don't verify

	// Resolve under the server's request context, so work stops if CoreDNS cancels the
	// request (e.g. a DoQ/DoT connection closes), and bound the total time: there is no
	// point in finishing a resolution the client has long given up on.
	if e.queryTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, e.queryTimeout)
		defer cancel()
	}

	// get a response
	rsp := e.R.Exchange(ctx, qmsg)
	if rsp == nil {
		return dns.RcodeServerFailure, errors.New("resolver failed: no response received")
	}
	if rsp.Err != nil {
		return dns.RcodeServerFailure, fmt.Errorf("resolver failed: %w", rsp.Err)
	}
	rmsg := rsp.Msg
	if rmsg == nil {
		return dns.RcodeServerFailure, errors.New("resolver failed: no message in response")
	}
	rmsg.Id = r.Id // in case QUIC or TLS is used
	rmsg.Question = []dns.Question{r.Question[0]}
	// bit hacky, our resolver does seem to always
	rmsg.AuthenticatedData = rsp.Auth == dnssec.Secure
	rmsg.Authoritative = false // resolver is not authoritative

	// remove DNSSEC related data from the response if do bit was not set
	edns0 := r.IsEdns0()
	if edns0 == nil || !edns0.Do() {
		// Helper to filter a slice in-place
		filterDNS := func(slice []dns.RR) []dns.RR {
			n := 0
			for _, rr := range slice {
				header := rr.Header()
				// Check if we should KEEP this record (filter out all dnssec related types)
				// RFC 4034, RFC 5155, and RFC 7344
				if header.Rrtype != dns.TypeRRSIG &&
					header.Rrtype != dns.TypeNSEC &&
					header.Rrtype != dns.TypeDS &&
					header.Rrtype != dns.TypeDNSKEY &&
					header.Rrtype != dns.TypeNSEC3 &&
					header.Rrtype != dns.TypeNSEC3PARAM &&
					header.Rrtype != dns.TypeCDS &&
					header.Rrtype != dns.TypeCDNSKEY {
					slice[n] = rr
					n++
				}
			}
			return slice[:n]
		}

		// Apply to each section
		rmsg.Answer = filterDNS(rmsg.Answer)
		rmsg.Ns = filterDNS(rmsg.Ns)
		rmsg.Extra = filterDNS(rmsg.Extra)

		// restored edns0 if existed
		if edns0 != nil {
			opt := rmsg.IsEdns0()
			if opt == nil {
				rmsg.SetEdns0(edns0.UDPSize(), false)
				opt = rmsg.IsEdns0()
			}
			opt.SetDo(edns0.Do())
		} else {
			// remove OPT record (copied from popEdns0)
			for i := len(rmsg.Extra) - 1; i >= 0; i-- {
				if rmsg.Extra[i].Header().Rrtype == dns.TypeOPT {
					rmsg.Extra = append(rmsg.Extra[:i], rmsg.Extra[i+1:]...)
				}
			}
		}
	}

	log.Debugf("Found response for query %s %s\n", rmsg.Question[0].Name, dns.TypeToString[rmsg.Question[0].Qtype])

	w.WriteMsg(rmsg)
	return rmsg.Rcode, nil
}

// Name implements the Handler interface.
func (e Resolver) Name() string { return "resolver" }
