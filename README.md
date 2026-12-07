# resolver

## Name

*resolver* - fully iterative DNSSEC-enabled resolver based on [resolver-lib](https://github.com/mr-torgue/resolver-lib) with support for post quantum cryptography.

## Description

CoreDNS supported resolving trough the forward plugin but did not have a dedicated iterative resolver.
This resolver plugin adds that functionality. The underlying library has support for DoQ (with 0-RTT) and DoT.

> [!NOTE]
> By default, we replace the standard `miekg/dns` module with `mr-torgue/dns` which is PQC-enabled.
> If you don't want this, remove the replace statement (`replace github.com/miekg/dns => github.com/mr-torgue/dns v1.2.2`) in `go.mod` and it should use the default.

> [!NOTE]
> When running `go test`, the mldsa44 tests will fail, unless the replace statement is activated.

## Compilation

This package will always be compiled as part of CoreDNS and not in a standalone way. It will require you to use `go get` or as a dependency on [plugin.cfg](https://github.com/coredns/coredns/blob/master/plugin.cfg).

The [manual](https://coredns.io/manual/toc/#what-is-coredns) will have more information about how to configure and extend the server with external plugins.

A simple way to consume this plugin, is by adding the following on [plugin.cfg](https://github.com/coredns/coredns/blob/master/plugin.cfg), and recompile it as [detailed on coredns.io](https://coredns.io/2017/07/25/compile-time-enabling-or-disabling-plugins/#build-with-compile-time-configuration-file).

~~~
example:github.com/coredns/example
~~~

Put this early in the plugin list, so that *example* is executed before any of the other plugins.

After this you can compile coredns by:

``` sh
go generate
go build
```

Or you can instead use make:

``` sh
make
```

## Syntax
The following options are supported:
~~~ txt
resolver {
	udptimeout [TimeString]  (default "400ms")
	tcptimeout [TimeString]  (default "1s")
	doqtimeout [TimeString]  (default "600ms")
	dottimeout [TimeString]  (default "1.5s")
	querytimeout [TimeString] (default "5s")
	hints [Filename]         (default "named.root")
	anchor [Filename]        (default "root-anchors.xml")
	udpsize: [Uint]          (default 1232)
	dnsport: [Uint]          (default 53)
	doqport: [Uint]          (default 853)
	dotport: [Uint]          (default 853)
	clients [String...]      (default "udp tcp")
	doq_only [String...]     (default nil)
	dot_only [String...]     (default nil)
	nodnssec
	notlsverify
	nocache
	notlscache
	nopqcmode
	log
}
~~~

`querytimeout` bounds the total time spent resolving one client query (all iterations, DNSSEC lookups and CNAME chasing). Resolution also stops when CoreDNS cancels the request.

`clients` lists the transports used to query authoritative servers, in any order (any of `udp`, `tcp`, `doq`, `dot`):

* only `udp`/`tcp`: UDP first, TCP on error or truncation;
* only `doq`/`dot`: DoQ first, then DoT, never falling back to unencrypted DNS;
* both encrypted and unencrypted clients: opportunistic encryption as described in [RFC 9539](https://www.rfc-editor.org/rfc/rfc9539.html).
  The query is sent over DNS and the encrypted transports at the same time, and the first good answer is used;
  once a nameserver is known to support DoQ/DoT, queries to it are only sent encrypted.

For example, to opportunistically use DoQ:

~~~ txt
resolver {
	clients udp tcp doq
	doqtimeout 1s
}
~~~

## Metrics

TBD

## Ready

This plugin reports readiness to the ready plugin. It will be immediately ready.

## Examples

TBD

## Also See

See the [manual](https://coredns.io/manual).
