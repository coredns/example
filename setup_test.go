package resolver

import (
	"reflect"
	"testing"
	"time"
	"unsafe"

	"github.com/coredns/caddy"
	"github.com/mr-torgue/resolver-lib"
	"github.com/stretchr/testify/assert"
)

// TestSetup tests the various things that should be parsed by setup.
// Make sure you also test for parse errors.
func TestSetup(t *testing.T) {
	c := caddy.NewTestController("dns", `resolver`)
	if err := setup(c); err != nil {
		t.Fatalf("Expected no errors, but got: %v", err)
	}
}

func TestResolverParse(t *testing.T) {

	tests := []struct {
		name              string
		input             string
		shouldErr         bool
		expectedDNSSEC    bool
		expectedPQCMode   bool
		expectedCache     bool
		expectedUDPSize   uint16
		expectedDotOnly   []string
		expectedDoqOnly   []string
		expectedProtocols []string
		expectedTimeouts  []time.Duration // udp, tcp, doq, dot
		expectedQueryTO   time.Duration   // 0: expect DefaultQueryTimeout

	}{
		{
			name:              "should work with most basic setup",
			input:             "resolver",
			shouldErr:         false,
			expectedDNSSEC:    true,
			expectedPQCMode:   false,
			expectedCache:     true,
			expectedUDPSize:   1232,
			expectedProtocols: []string{"udp", "tcp"},
			expectedTimeouts:  []time.Duration{resolver.DefaultTimeoutUDP, resolver.DefaultTimeoutTCP, resolver.DefaultTimeoutDOQ, resolver.DefaultTimeoutDOT},
		},
		{
			name: "should fail because of non-existent option",
			input: `resolver {
				no_reload
			}`,
			expectedUDPSize: 1232,
			expectedCache:   true,
			shouldErr:       true,
		},
		{
			name: "should with complex settings",
			input: `resolver {
				udpsize 1300
				nodnssec
			}`,
			expectedUDPSize: 1300,
			shouldErr:       false,
			expectedCache:   true,
			expectedDNSSEC:  false,
		},
		{
			name: "should disable cache",
			input: `resolver {
				udpsize 1300
				notlscache
				nocache
			}`,
			expectedUDPSize: 1300,
			shouldErr:       false,
			expectedCache:   false,
			expectedDNSSEC:  true,
		},
		{
			name: "should disable cache",
			input: `resolver {
				hints "named.root"
				anchor "root-anchors.xml"
				clients doq
				notlsverify
				nocache
				notlscache
			}`,
			expectedUDPSize: 1232,
			shouldErr:       false,
			expectedCache:   false,
			expectedDNSSEC:  true,
		},
		{
			name: "should set multiple clients in any order",
			input: `resolver {
				clients tcp doq udp dot
			}`,
			expectedUDPSize:   1232,
			expectedCache:     true,
			expectedDNSSEC:    true,
			expectedProtocols: []string{"doq", "dot", "udp", "tcp"},
		},
		{
			name: "should set a single client",
			input: `resolver {
				clients udp
			}`,
			expectedUDPSize:   1232,
			expectedCache:     true,
			expectedDNSSEC:    true,
			expectedProtocols: []string{"udp"},
		},
		{
			name: "should set the timeouts per client",
			input: `resolver {
				udptimeout 100ms
				tcptimeout 200ms
				doqtimeout 300ms
				dottimeout 4s
			}`,
			expectedUDPSize:  1232,
			expectedCache:    true,
			expectedDNSSEC:   true,
			expectedTimeouts: []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 300 * time.Millisecond, 4 * time.Second},
		},
		{
			name:            "should set the query timeout",
			input:           "resolver {\n querytimeout 2500ms\n}",
			expectedUDPSize: 1232,
			expectedCache:   true,
			expectedDNSSEC:  true,
			expectedQueryTO: 2500 * time.Millisecond,
		},
		{
			name: "should set doqOnly",
			input: `resolver {
				hints "named.root"
				anchor "root-anchors.xml"
				clients doq
				doq_only "1.1.1.1" "test.domain.com"
				notlsverify
				nocache
				notlscache
			}`,
			expectedUDPSize: 1232,
			shouldErr:       false,
			expectedCache:   false,
			expectedDNSSEC:  true,
			expectedDoqOnly: []string{"1.1.1.1", "test.domain.com"},
		},
		{name: "should fail on an invalid query timeout", input: "resolver {\n querytimeout 0s\n}", shouldErr: true},
		{name: "should fail without clients", input: "resolver {\n clients\n}", shouldErr: true},
		{name: "should fail on an unknown client", input: "resolver {\n clients udp quic\n}", shouldErr: true},
		{name: "should fail on an invalid timeout", input: "resolver {\n doqtimeout fast\n}", shouldErr: true},
		{name: "should fail on a negative timeout", input: "resolver {\n udptimeout -1s\n}", shouldErr: true},
		{name: "should fail on a missing timeout", input: "resolver {\n dottimeout\n}", shouldErr: true},
		{name: "should fail on the removed timeout option", input: "resolver {\n timeout 1s\n}", shouldErr: true},
		{name: "should fail on the removed nofallback option", input: "resolver {\n nofallback\n}", shouldErr: true},
		{name: "should fail on the removed clientType option", input: "resolver {\n clientType udp\n}", shouldErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := caddy.NewTestController("dns", test.input)
			rslvr, err := resolverParse(c)

			if test.shouldErr {
				assert.NotNil(t, err, "expected an error")
				//assert.ErrorContains(t, err, tt.expectedError, "lookup errors should match")
			} else {
				assert.Nil(t, err, "did not expect an error")
				assert.NotNil(t, rslvr, "resolver should not be nil")
				assert.Equal(t, test.expectedDNSSEC, rslvr.DNSSEC)
				assert.Equal(t, test.expectedUDPSize, rslvr.udpsize)
				expectedQueryTO := test.expectedQueryTO
				if expectedQueryTO == 0 {
					expectedQueryTO = DefaultQueryTimeout
				}
				assert.Equal(t, expectedQueryTO, rslvr.queryTimeout)
				// CAREFUL: MIGHT BREAK!
				v := reflect.ValueOf(rslvr.R).Elem()
				configField := v.FieldByName("config")
				configPtr := *(*(*resolver.Config))(unsafe.Pointer(configField.UnsafeAddr()))
				cv := reflect.ValueOf(configPtr).Elem()
				tlsCache := cv.FieldByName("tlsCache")
				dnsCache := cv.FieldByName("cache")
				dot_only := cv.FieldByName("dotOnly") //.Interface().(map[string]bool)
				doq_only := cv.FieldByName("doqOnly") //.Interface().(map[string]bool)
				assert.True(t, dot_only.IsValid())
				assert.True(t, doq_only.IsValid())
				//if len(test.expectedDoqOnly) > 0 {
				//	doq_only_map := doq_only.Interface().(map[string]bool)
				//	for _, e := range test.expectedDoqOnly {
				//		assert.True(t, doq_only_map[e])
				//	}
				//}
				assert.True(t, tlsCache.IsValid())
				if test.expectedProtocols != nil {
					protocols := cv.FieldByName("protocols")
					got := make([]string, protocols.Len())
					for i := range got {
						got[i] = protocols.Index(i).String()
					}
					assert.Equal(t, test.expectedProtocols, got)
				}
				if test.expectedTimeouts != nil {
					var got []time.Duration
					for _, name := range []string{"udpTimeout", "tcpTimeout", "doqTimeout", "dotTimeout"} {
						got = append(got, time.Duration(cv.FieldByName(name).Int()))
					}
					assert.Equal(t, test.expectedTimeouts, got)
				}
				if test.expectedCache {
					assert.False(t, tlsCache.IsNil())
					assert.False(t, dnsCache.IsNil())
				} else {
					assert.True(t, tlsCache.IsNil())
					assert.True(t, dnsCache.IsNil())
				}
			}
		})
	}
}
