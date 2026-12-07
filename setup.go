package resolver

import (
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/coredns/caddy"
	"github.com/coredns/coredns/core/dnsserver"
	"github.com/coredns/coredns/plugin"
	clog "github.com/coredns/coredns/plugin/pkg/log"
	"github.com/mr-torgue/resolver-lib"
)

// init registers this plugin.
func init() { plugin.Register("resolver", setup) }

// setup is the function that gets called when the config parser see the token "resolver".
// TODO(mr-torgue): stricter checks
func setup(c *caddy.Controller) error {
	// parse configuration
	R, err := resolverParse(c)
	if err != nil {
		return plugin.Error("resolver", err)
	}
	// r := dnsr.NewResolver(dnsr.WithExpire(true))
	dnsserver.GetConfig(c).AddPlugin(func(next plugin.Handler) plugin.Handler {
		R.Next = next
		return R
	})

	// All OK, return a nil error.
	return nil
}

func fileExists(s string) bool {
	_, err := os.Stat(s)
	return err == nil
}

// DefaultQueryTimeout is the default upper bound on resolving one client query.
// Stub resolvers typically give up after ~5s, so continuing beyond that is wasted work.
const DefaultQueryTimeout = 5 * time.Second

// resolveParse parses the config file. Format:
//
//	resolver {
//		udptimeout [TimeString]  (default "400ms")
//		tcptimeout [TimeString]  (default "1s")
//		doqtimeout [TimeString]  (default "600ms")
//		dottimeout [TimeString]  (default "1.5s")
//		querytimeout [TimeString] (default "5s"; upper bound on resolving one client query)
//		hints [Filename]         (default "named.root")
//		anchor [Filename]        (default "root-anchors.xml")
//		udpsize: [Uint]          (default 1232)
//		dnsport: [Uint]          (default 53)
//		doqport: [Uint]          (default 853)
//		dotport: [Uint]          (default 853)
//		clients [String...]      (default "udp tcp"; any of udp, tcp, doq, dot)
//		doq_only [String...]     (default ""; IP or Domain)
//		dot_only [String...]     (default ""; IP or Domain)
//		nodnssec
//		notlsverify
//		nocache
//		notlscache
//		nopqcmode
//		log
//	}
//
// TODO(mr-torgue): tighter checks
func resolverParse(c *caddy.Controller) (*Resolver, error) {

	var R = new(Resolver)
	// set default values
	var (
		udpTimeout          = resolver.DefaultTimeoutUDP
		tcpTimeout          = resolver.DefaultTimeoutTCP
		doqTimeout          = resolver.DefaultTimeoutDOQ
		dotTimeout          = resolver.DefaultTimeoutDOT
		hints               = "named.root"
		anchor              = "root-anchors.xml"
		dnsPort      uint16 = 53
		doqPort      uint16 = 853
		dotPort      uint16 = 853
		clients             = []string{"udp", "tcp"}
		doq_only            = []string{}
		dot_only            = []string{}
		tlsverify           = true
		dnsCacheSize        = resolver.DefaultCacheSize
		tlsCacheSize        = resolver.DefaultTLSCacheSize
		pqcmode             = true
		logging             = false
	)
	R.DNSSEC = true
	R.udpsize = 1232
	R.queryTimeout = DefaultQueryTimeout

	for c.Next() {
		for c.NextBlock() {
			switch c.Val() {
			case "udptimeout", "tcptimeout", "doqtimeout", "dottimeout", "querytimeout":
				name := c.Val()
				if !c.NextArg() {
					return nil, c.Errf("%s not provided, format: %s \"[TIMESTRING]\"", name, name)
				}
				d, err := time.ParseDuration(c.Val())
				if err != nil || d <= 0 {
					return nil, c.Errf("invalid duration for %s: %s", name, c.Val())
				}
				switch name {
				case "udptimeout":
					udpTimeout = d
				case "tcptimeout":
					tcpTimeout = d
				case "doqtimeout":
					doqTimeout = d
				case "dottimeout":
					dotTimeout = d
				case "querytimeout":
					R.queryTimeout = d
				}
			case "hints":
				if !c.NextArg() {
					return nil, c.Errf("hints file not provided, format: hints \"[FILENAME]\"")
				}
				hints = c.Val()
				if !fileExists(hints) {
					return nil, c.Errf("file %s does not exist", hints)
				}
			case "anchor":
				if !c.NextArg() {
					return nil, c.Errf("anchor file not provided, format: anchor \"[FILENAME]\"")
				}
				anchor = c.Val()
				if !fileExists(anchor) {
					return nil, c.Errf("file %s does not exist", anchor)
				}
			case "udpsize":
				if !c.NextArg() {
					return nil, c.Errf("udpsize not provided, format: udpsize \"[UINT]\"")
				}
				tmpsize, err := strconv.ParseUint(c.Val(), 10, 16)
				if err != nil {
					return nil, c.Errf("could not parse unsigned integer %s for udpsize: %s", c.Val(), err)
				}
				R.udpsize = uint16(tmpsize)
			case "dnsport":
				if !c.NextArg() {
					return nil, c.Errf("dnsport not provided, format: dnsport \"[UINT]\"")
				}
				tmpsize, err := strconv.ParseUint(c.Val(), 10, 16)
				if err != nil {
					return nil, c.Errf("could not parse unsigned integer %s for dnsport: %s", c.Val(), err)
				}
				dnsPort = uint16(tmpsize)
			case "doqport":
				if !c.NextArg() {
					return nil, c.Errf("doqport not provided, format: doqport \"[UINT]\"")
				}
				tmpsize, err := strconv.ParseUint(c.Val(), 10, 16)
				if err != nil {
					return nil, c.Errf("could not parse unsigned integer %s for doqport: %s", c.Val(), err)
				}
				doqPort = uint16(tmpsize)
			case "dotport":
				if !c.NextArg() {
					return nil, c.Errf("dotport not provided, format: dotport \"[UINT]\"")
				}
				tmpsize, err := strconv.ParseUint(c.Val(), 10, 16)
				if err != nil {
					return nil, c.Errf("could not parse unsigned integer %s for dotport: %s", c.Val(), err)
				}
				dotPort = uint16(tmpsize)
			case "clients":
				clients = c.RemainingArgs()
				if len(clients) == 0 {
					return nil, c.Errf("clients not provided, format: clients [udp|tcp|doq|dot]...")
				}
				for _, client := range clients {
					if !slices.Contains([]string{"udp", "tcp", "doq", "dot"}, client) {
						return nil, c.Errf("unknown client %q: clients only supports udp, tcp, doq, and dot", client)
					}
				}
			case "doq_only":
				doq_only = c.RemainingArgs()
			case "dot_only":
				dot_only = c.RemainingArgs()
			case "nodnssec":
				R.DNSSEC = false
			case "notlsverify":
				tlsverify = false
			case "nocache":
				dnsCacheSize = 0
			case "notlscache":
				tlsCacheSize = 0
			case "nopqcmode":
				pqcmode = false
			case "log":
				logging = true
			default:
				return nil, c.Errf("unknown property '%s'", c.Val())
			}
		}
	}
	if logging {
		var logr = clog.NewWithPlugin("resolver-lib")
		resolver.SetLogger(logr)
	}
	rslvr := resolver.NewResolver(resolver.ConfigBuilder(
		resolver.WithClients(clients...),
		resolver.WithDoQOnly(doq_only...),
		resolver.WithDoTOnly(dot_only...),
		resolver.WithCustomRoot(hints, anchor),
		resolver.WithTimeouts(udpTimeout, tcpTimeout, dotTimeout, doqTimeout),
		resolver.WithTLSVerification(tlsverify),
		resolver.WithPQCMode(pqcmode),
		resolver.WithUDPSize(R.udpsize),
		resolver.WithDNSPort(int(dnsPort)),
		resolver.WithDoQPort(int(doqPort)),
		resolver.WithDoTPort(int(dotPort)),
		resolver.WithCache(dnsCacheSize),
		resolver.WithTLSCache(tlsCacheSize),
	))
	// return error if we could not create the resolver
	if rslvr == nil {
		return nil, c.Errf("could not create resolver")
	}
	R.R = rslvr
	return R, nil
}
