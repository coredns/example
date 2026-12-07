package resolver

import (
	"context"
	"strings"
	"testing"

	"github.com/coredns/caddy"
	"github.com/coredns/coredns/plugin/pkg/dnstest"
	"github.com/coredns/coredns/plugin/test"
	"github.com/miekg/dns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ExpectedRR struct {
	qtype uint16
	value string
}

type TestCase struct {
	name              string
	qname             string
	qtype             uint16
	rcode             int
	expectedNrAnswers int
	expectedAnswers   []ExpectedRR
	expectedNrAuth    int
	expectedAuth      []ExpectedRR
	expectedNrExtra   int
	expectedExtra     []ExpectedRR
}

type TestCaseConfig struct {
	name      string
	config    string
	shouldErr bool
	testCases []TestCase
}

// match returns true if rr is in the expectedRRs slice ("" is accept any)
func match(rr dns.RR, expectedRRs []ExpectedRR) (bool, int) {
	for i, expectedRR := range expectedRRs {
		// match if "" (functions as a wildcard)
		if expectedRR.qtype == rr.Header().Rrtype && (strings.Contains(rr.String(), expectedRR.value) || expectedRR.value == "") {
			return true, i
		}
	}
	return false, 0
}

// matchall returns true iff rrs and expectedRRs are the same
func matchall(rrs []dns.RR, expectedRRs []ExpectedRR) bool {
	matchedIndices := make(map[int]bool)
	for _, rr := range rrs {
		matched, index := match(rr, expectedRRs)
		if matched {
			if matchedIndices[index] {
				return false
			}
			matchedIndices[index] = true
		}
	}
	return len(matchedIndices) == len(expectedRRs)
}

// Test for empty or nil questions
func TestResolverEmptyQuestions(t *testing.T) {
	ctx := context.TODO()
	rec := dnstest.NewRecorder(&test.ResponseWriter{})
	config := `resolver {
				udptimeout "5s"
				tcptimeout "5s"
				clients udp tcp
			}
	`
	c := caddy.NewTestController("dns", config)
	x, err := resolverParse(c)
	x.Next = test.ErrorHandler()
	assert.Nil(t, err, "expected no error during setup")

	// Test case 1: Empty questions slice
	t.Run("Empty Questions", func(t *testing.T) {
		qmsg := &dns.Msg{}
		qmsg.Question = []dns.Question{}
		rcode, err := x.ServeDNS(ctx, rec, qmsg)
		assert.Nil(t, err, "expected no error")
		assert.Equal(t, dns.RcodeFormatError, rcode, "expected RcodeFormatError for empty questions")
	})

	// Test case 2: Nil questions
	t.Run("Nil Questions", func(t *testing.T) {
		qmsg := &dns.Msg{}
		qmsg.Question = nil
		rcode, err := x.ServeDNS(ctx, rec, qmsg)
		assert.Nil(t, err, "expected no error")
		assert.Equal(t, dns.RcodeFormatError, rcode, "expected RcodeFormatError for nil questions")
	})
}

func TestResolver(t *testing.T) {

	//ctx := context.TODO()
	rec := dnstest.NewRecorder(&test.ResponseWriter{})
	tests := []TestCaseConfig{
		{
			name: "UDP resolver without EDNS",
			config: `resolver {
			udptimeout "5s"
			tcptimeout "5s"
			clients udp tcp
		}
			`,
			shouldErr: false,
			testCases: []TestCase{
				{
					name:              "[UDP] Client should return A record of example.com",
					qname:             "example.com",
					qtype:             dns.TypeA,
					rcode:             dns.RcodeSuccess,
					expectedNrAnswers: 2,
					expectedAnswers: []ExpectedRR{
						{dns.TypeA, "104.20.23.154"},
						{dns.TypeA, "172.66.147.243"},
					},
					expectedNrAuth: 0,
					expectedAuth:   []ExpectedRR{},
					//expectedNrExtra: 1,
					//expectedExtra: []ExpectedRR {
					//	{dns.TypeOPT, "",},
					//},

				},
				{
					name:              "[UDP] Client should return A record and CNAME record of www.github.com",
					qname:             "www.github.com",
					qtype:             dns.TypeA,
					rcode:             dns.RcodeSuccess,
					expectedNrAnswers: 2,
					expectedAnswers: []ExpectedRR{
						{dns.TypeA, ""},
						{dns.TypeCNAME, "github.com."},
					},
					expectedNrAuth: 0,
					expectedAuth:   []ExpectedRR{},
				},
				{ // very buggy: one added txt record will make this fail...
					name:              "[UDP] Client should return TXT records and CNAME record of www.github.com",
					qname:             "www.github.com",
					qtype:             dns.TypeTXT,
					rcode:             dns.RcodeSuccess,
					expectedNrAnswers: 25,
					expectedAnswers: []ExpectedRR{
						{dns.TypeTXT, "stripe-verification=f88ef17321660a01bab1660454192e014defa29ba7b8de9633c69d6b4912217f"},
						{dns.TypeTXT, "docusign=087098e3-3d46-47b7-9b4e-8a23028154cd"},
						{dns.TypeTXT, "TAILSCALE-xOzoDvFUzZr5YYVCQFuD"},
						{dns.TypeTXT, "krisp-domain-verification=ZlyiK7XLhnaoUQb2hpak1PLY7dFkl1WE"},
						{dns.TypeTXT, "adobe-idp-site-verification=b92c9e999aef825edc36e0a3d847d2dbad5b2fc0e05c79ddd7a16139b48ecf4b"},
						{dns.TypeTXT, "shopify-verification-code=t1YPwcmvnxZyBycaCpk1MPyWoFs72o"},
						{dns.TypeTXT, "loom-site-verification=f3787154f1154b7880e720a511ea664d"},
						{dns.TypeTXT, "atlassian-domain-verification=jjgw98AKv2aeoYFxiL/VFaoyPkn3undEssTRuMg6C/3Fp/iqhkV4HVV7WjYlVeF8"},
						{dns.TypeTXT, "facebook-domain-verification=39xu4jzl7roi7x0n93ldkxjiaarx50"},
						{dns.TypeTXT, "jamf-site-verification=XtaPNIYghF_e_xRDI8CjgQ"},
						{dns.TypeTXT, "google-site-verification=82Le34Flgtd15ojYhHlGF_6g72muSjamlMVThBOJpks"},
						{dns.TypeTXT, "00Dd0000000hHE0=1TBKg000000TN2r"},
						{dns.TypeTXT, "MS=ms58704441"},
						{dns.TypeTXT, "miro-verification=d2e174fdb00c71e0bcf58f8e58c3da2dd80dcfa9"},
						{dns.TypeTXT, "apple-domain-verification=RyQhdzTl6Z6x8ZP4"},
						{dns.TypeTXT, "calendly-site-verification=at0DQARi7IZvJtXQAWhMqpmIzpvoBNF7aam5VKKxP"},
						{dns.TypeTXT, "MS=ms44452932"},
						{dns.TypeTXT, "google-site-verification=UTM-3akMgubp6tQtgEuAkYNYLyYAvpTnnSrDMWoDR3o"},
						{dns.TypeTXT, "MS=6BF03E6AF5CB689E315FB6199603BABF2C88D805"},
						{dns.TypeTXT, "anthropic-domain-verification-4az7qn=if8YWuRRqwLycGJDooumzHtxm"},
						{dns.TypeTXT, "serval-domain-verification-ydryhj=qbkiEakpwEpTvHh5fIiCqtaue"},
						{dns.TypeTXT, "v=spf1"},
						{dns.TypeTXT, "cursor-domain-verification-gtfwmt=1rfLOtiTngX5QSxD5HvNKTvm"},
						{dns.TypeTXT, "openai-domain-verification=dv-3nh33eQwdkotMIAzLrIDVZo1"},
						{dns.TypeCNAME, "github.com."},
					},
					expectedNrAuth: 0,
					expectedAuth:   []ExpectedRR{},
				},
				{
					name:              "[UDP] Client should return NXDOMAIN",
					qname:             "1.com",
					qtype:             dns.TypeA,
					rcode:             dns.RcodeNameError,
					expectedNrAnswers: 0,
					expectedAnswers:   []ExpectedRR{},
					expectedNrAuth:    0,
					expectedAuth:      []ExpectedRR{},
				},
				{
					name:              "[UDP] Test out-of-bailiwick",
					qname:             "pnnl.gov",
					qtype:             dns.TypeA,
					rcode:             dns.RcodeSuccess,
					expectedNrAnswers: 1,
					expectedAnswers: []ExpectedRR{
						{dns.TypeA, "192.101.105.198"},
					},
					expectedNrAuth: 0,
					expectedAuth:   []ExpectedRR{},
				},
				{
					name:              "[UDP] Client should return TXT",
					qname:             "folmer.info",
					qtype:             dns.TypeTXT,
					rcode:             dns.RcodeSuccess,
					expectedNrAnswers: 2,
					expectedAnswers: []ExpectedRR{
						{dns.TypeTXT, "v=spf1"},
						{dns.TypeTXT, "protonmail-verification=9fcd905c800df450c63a61d5585f0ad3439bc0f5"},
					},
					expectedNrAuth: 0,
					expectedAuth:   []ExpectedRR{},
				}, /*
					{
						name: "[UDP] Client should truncate but still work",
						qname: "cisco.com",
						qtype: dns.TypeTXT,
						rcode: dns.RcodeSuccess,
						expectedNrAnswers: 85,
						expectedAnswers: []ExpectedRR {}, // skip this check
						expectedNrAuth: 0,
						expectedAuth: []ExpectedRR {},
					},*/
				// test truncated
				// test with dnssec
				// test with dnss
			},
		},
		{
			name: "UDP resolver with timeout issues",
			config: ` resolver {
				udptimeout "1ms"
				tcptimeout "1ms"
				clients udp tcp
				udpsize 8192
			}
			`,
			shouldErr: true,
			testCases: []TestCase{
				{
					name:              "[UDP] Client should timeout",
					qname:             "reddit.com",
					qtype:             dns.TypeA,
					rcode:             dns.RcodeServerFailure,
					expectedNrAnswers: 0,
					expectedAnswers:   []ExpectedRR{},
					expectedNrAuth:    0,
					expectedAuth:      []ExpectedRR{},
				},
			},
		},
	}

	// loop over client configurations
	for _, ttconfig := range tests {

		// setup Resolver using resolverParse
		c := caddy.NewTestController("dns", ttconfig.config)
		x, err := resolverParse(c)
		x.Next = test.ErrorHandler()
		assert.Nil(t, err, "expected an error")
		var (
			qmsg dns.Msg
		)

		for _, tt := range ttconfig.testCases {
			t.Run(tt.name, func(t *testing.T) {
				qmsg.SetQuestion(dns.Fqdn(tt.qname), tt.qtype)
				rcode, _ := x.ServeDNS(context.Background(), rec, &qmsg)
				rmsg := rec.Msg

				require.NotNil(t, rmsg, "response should not be nil")
				assert.Equal(t, tt.rcode, rcode, "rcodes should match")
				if !ttconfig.shouldErr {
					assert.Equal(t, tt.expectedNrAnswers, len(rmsg.Answer), "expected a different number of results")
					if len(tt.expectedAnswers) > 0 {
						assert.True(t, matchall(rmsg.Answer, tt.expectedAnswers), "matchall for answers failed")
					}
					if len(tt.expectedAuth) > 0 {
						assert.True(t, matchall(rmsg.Ns, tt.expectedAuth), "matchall for authoritative failed")
					}
					if len(tt.expectedExtra) > 0 {
						assert.True(t, matchall(rmsg.Extra, tt.expectedExtra), "matchall for additional failed")
					}
				}
			})
		}
	}
}

// tests if the AD bit is set and no DNSSEC results are returned
func TestResolverAD(t *testing.T) {

	ctx := context.TODO()
	rec := dnstest.NewRecorder(&test.ResponseWriter{})
	config := `resolver {
		udptimeout "2s"
		tcptimeout "2s"
		clients udp tcp
	}
	`
	c := caddy.NewTestController("dns", config)
	x, _ := resolverParse(c)
	x.Next = test.ErrorHandler()

	// test for DNSSEC enabled domain
	var qmsg *dns.Msg
	qmsg = &dns.Msg{}
	qmsg.SetQuestion(dns.Fqdn("cloudflare.com"), dns.TypeA)
	//qmsg.SetEdns0(512, false)
	rcode, err := x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg := rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.True(t, rmsg.AuthenticatedData)
	sections := [][]dns.RR{rmsg.Answer, rmsg.Ns, rmsg.Extra}
	for _, section := range sections {
		for i := len(section) - 1; i >= 0; i-- {
			assert.NotContains(t, []uint16{dns.TypeRRSIG, dns.TypeNSEC, dns.TypeDS, dns.TypeDNSKEY}, section[i].Header().Rrtype)
		}
	}

	// test for DNSSEC enabled domain but with EDNS0 set (DO=false)
	qmsg = &dns.Msg{}
	qmsg.SetQuestion(dns.Fqdn("cloudflare.com"), dns.TypeA)
	qmsg.SetEdns0(512, false)
	rcode, err = x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.True(t, rmsg.AuthenticatedData)
	sections = [][]dns.RR{rmsg.Answer, rmsg.Ns, rmsg.Extra}
	for _, section := range sections {
		for i := len(section) - 1; i >= 0; i-- {
			assert.NotContains(t, []uint16{dns.TypeRRSIG, dns.TypeNSEC, dns.TypeDS, dns.TypeDNSKEY}, section[i].Header().Rrtype)
		}
	}

	// test for DNSSEC enabled domain but with EDNS0 set (DO=true)
	qmsg = &dns.Msg{}
	qmsg.SetQuestion(dns.Fqdn("cloudflare.com"), dns.TypeA)
	qmsg.SetEdns0(4096, true)
	rcode, err = x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.True(t, rmsg.AuthenticatedData)
	assert.False(t, rmsg.Authoritative)

	// test for non-DNSSEC domain
	qmsg = &dns.Msg{}
	qmsg.SetQuestion(dns.Fqdn("cisco.com"), dns.TypeA)
	//qmsg.SetEdns0(512, false)
	rcode, err = x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.False(t, rmsg.AuthenticatedData)
	assert.False(t, rmsg.Authoritative)

	// test case
	qmsg = &dns.Msg{}
	qmsg.SetQuestion("Sidn.NL.", dns.TypeA)
	qmsg.Question[0].Name = "SidN.nl."
	qmsg.SetEdns0(4096, true)
	rcode, err = x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.True(t, rmsg.AuthenticatedData)
	assert.False(t, rmsg.Authoritative)

	// test CD flag
	qmsg = &dns.Msg{}
	qmsg.SetQuestion("Sidn.NL.", dns.TypeA)
	qmsg.Question[0].Name = "SidN.nl."
	qmsg.SetEdns0(4096, true)
	qmsg.CheckingDisabled = true
	rcode, err = x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.False(t, rmsg.AuthenticatedData)
	assert.False(t, rmsg.Authoritative)

	// test with DO flag but without checking disabled (should still set AD)
	qmsg = &dns.Msg{}
	qmsg.SetQuestion("Sidn.NL.", dns.TypeA)
	qmsg.Question[0].Name = "SidN.nl."
	qmsg.SetEdns0(4096, false)
	rcode, err = x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.True(t, rmsg.AuthenticatedData)
	assert.False(t, rmsg.Authoritative)

	// test with DO flag but with checking disabled
	qmsg = &dns.Msg{}
	qmsg.SetQuestion("Sidn.NL.", dns.TypeA)
	qmsg.Question[0].Name = "SidN.nl."
	qmsg.SetEdns0(4096, false)
	qmsg.CheckingDisabled = true
	rcode, err = x.ServeDNS(ctx, rec, qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.False(t, rmsg.AuthenticatedData)
	assert.False(t, rmsg.Authoritative)
}

func TestResolverFallback(t *testing.T) {
	ctx := context.TODO()
	rec := dnstest.NewRecorder(&test.ResponseWriter{})
	config := `resolver {
		udptimeout "3s"
		tcptimeout "3s"
		clients udp tcp
	}
	`
	c := caddy.NewTestController("dns", config)
	x, _ := resolverParse(c)
	x.Next = test.ErrorHandler()

	// test for DNSSEC enabled domain
	var qmsg dns.Msg
	qmsg.SetQuestion(dns.Fqdn("cisco.com"), dns.TypeTXT)
	//qmsg.SetEdns0(8192, false)
	rcode, err := x.ServeDNS(ctx, rec, &qmsg)
	assert.Nil(t, err)
	rmsg := rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.False(t, rmsg.AuthenticatedData)
	assert.False(t, rmsg.Truncated)

	// test no fallback
	config = `resolver {
		udptimeout "5s"
		clients udp
		nodnssec
	}
	`
	c = caddy.NewTestController("dns", config)
	x, _ = resolverParse(c)
	x.Next = test.ErrorHandler()

	qmsg.SetQuestion(dns.Fqdn("cisco.com"), dns.TypeTXT)
	//qmsg.SetEdns0(8192, false)
	rcode, err = x.ServeDNS(ctx, rec, &qmsg)
	assert.Nil(t, err)
	rmsg = rec.Msg
	assert.Equal(t, dns.RcodeSuccess, rcode)
	assert.False(t, rmsg.AuthenticatedData)
	assert.True(t, rmsg.Truncated)
}

// test if we respect the RD flag
func TestResolverRDFlag(t *testing.T) {
	ctx := context.TODO()
	rec := dnstest.NewRecorder(&test.ResponseWriter{})
	config := `resolver {
		udptimeout "3s"
		tcptimeout "3s"
		clients udp tcp
	}
	`
	c := caddy.NewTestController("dns", config)
	x, _ := resolverParse(c)

	var qmsg dns.Msg
	qmsg.SetQuestion(dns.Fqdn("cisco.com"), dns.TypeTXT)
	qmsg.RecursionDesired = false
	_, err := x.ServeDNS(ctx, rec, &qmsg)
	assert.NotNil(t, err)
}

// Tests real DNSSEC validation scenarios by connecting to the dnstest.dev
// domains through the plugin.
// Note: the mldsa44 cases only work if the pqc dns library is used.
// Note: high timeout to make sure that the deadline is not exceeded, which happens easily if a VPN is used
func TestResolverDNSTestDev(t *testing.T) {
	type DNSTestCase struct {
		name        string
		qname       string
		rcode       int
		ad          bool
		errContains string
		sigAlg      string
		expected    string
	}

	tests := []DNSTestCase{
		{"alg13.dnstest.dev apex validates as Secure (ECDSA P-256, alg 13)", "alg13.dnstest.dev", dns.RcodeSuccess, true, "", "RRSIG\tA 13", "188.114.96.0"},
		{"valid.alg13.dnstest.dev", "valid.alg13.dnstest.dev", dns.RcodeSuccess, true, "", "RRSIG\tA 13", "188.114.96.0"},
		{"invalid.alg13.dnstest.dev", "invalid.alg13.dnstest.dev", dns.RcodeServerFailure, false, "signature is invalid", "", ""},
		{"expired.alg13.dnstest.dev", "expired.alg13.dnstest.dev", dns.RcodeServerFailure, false, "current time is outside of the msg validity period", "", ""},
		{"invalid-dnskey.alg13.dnstest.dev", "invalid-dnskey.alg13.dnstest.dev", dns.RcodeServerFailure, false, "failed to verify with key", "", ""},
		{"expired-dnskey.alg13.dnstest.dev", "expired-dnskey.alg13.dnstest.dev", dns.RcodeServerFailure, false, "current time is outside of the msg validity period", "", ""},
		{"mldsa44.dnstest.dev apex validates as Secure (ML-DSA-44, alg 18)", "mldsa44.dnstest.dev", dns.RcodeSuccess, true, "", "RRSIG\tA 18", "188.114.96.0"},
		{"valid.mldsa44.dnstest.dev", "valid.mldsa44.dnstest.dev", dns.RcodeSuccess, true, "", "RRSIG\tA 18", "188.114.96.0"},
		{"invalid.mldsa44.dnstest.dev", "invalid.mldsa44.dnstest.dev", dns.RcodeServerFailure, false, "signature is invalid", "", ""},
		{"expired.mldsa44.dnstest.dev", "expired.mldsa44.dnstest.dev", dns.RcodeServerFailure, false, "current time is outside of the msg validity period", "", ""},
		{"invalid-dnskey.mldsa44.dnstest.dev", "invalid-dnskey.mldsa44.dnstest.dev", dns.RcodeServerFailure, false, "failed to verify data with key", "", ""},
		{"expired-dnskey.mldsa44.dnstest.dev", "expired-dnskey.mldsa44.dnstest.dev", dns.RcodeServerFailure, false, "current time is outside of the msg validity period", "", ""},
		{"dual-valid.mldsa44.dnstest.dev (alg 13 and 18)", "dual-valid.mldsa44.dnstest.dev", dns.RcodeSuccess, true, "", "RRSIG\tA 18", "188.114.96.0"},
		{"upgrade.mldsa44.dnstest.dev", "upgrade.mldsa44.dnstest.dev", dns.RcodeSuccess, true, "", "RRSIG\tA 18", "188.114.96.0"},
		// Note: by default our server needs only 1 signature to be valid (downgrade attacks work)
		{"downgrade.mldsa44.dnstest.dev", "downgrade.mldsa44.dnstest.dev", dns.RcodeSuccess, true, "", "RRSIG\tA 18", "188.114.96.0"},
	}

	ctx := context.TODO()
	rec := dnstest.NewRecorder(&test.ResponseWriter{})
	config := `resolver {
        udptimeout "10s"
        tcptimeout "10s"
        clients udp tcp
    }
    `
	c := caddy.NewTestController("dns", config)
	x, err := resolverParse(c)
	require.NoError(t, err)
	x.Next = test.ErrorHandler()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			qmsg := new(dns.Msg)
			qmsg.SetQuestion(dns.Fqdn(tt.qname), dns.TypeA)
			// DO bit set, so the plugin keeps the RRSIGs in the response
			qmsg.SetEdns0(1232, true)

			rcode, err := x.ServeDNS(ctx, rec, qmsg)
			assert.Equal(t, tt.rcode, rcode, "rcodes should match")
			if tt.errContains != "" {
				// bogus responses are not written, the plugin returns SERVFAIL and the validation error
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				require.NoError(t, err)
				rmsg := rec.Msg
				require.NotNil(t, rmsg, "response should not be nil")
				assert.Equal(t, tt.ad, rmsg.AuthenticatedData, "AD bits should match")
				assert.Contains(t, rmsg.String(), tt.expected, "answers should match")
				assert.Contains(t, rmsg.String(), tt.sigAlg, "answers should contain an RRSIG with the expected algorithm")
			}
		})
	}
}
