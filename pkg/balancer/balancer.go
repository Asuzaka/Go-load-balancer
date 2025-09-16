package balancer

import (
	"go-loadbalancer/pkg/health"
	"net/http/httputil"
	"net/url"
	"sync/atomic"
	"time"
)

type Server struct {
	URL   *url.URL
	Alive atomic.Bool
	Proxy *httputil.ReverseProxy
}

type RoundRobinBalancer struct {
	servers []*Server
	counter uint64
}

func NewRoundRobinBalancer(servers []string) *RoundRobinBalancer {
	var srv []*Server
	for _, s := range servers {
		u, _ := url.Parse(s)
		server := &Server{
			URL:   u,
			Proxy: httputil.NewSingleHostReverseProxy(u),
		}
		server.Alive.Store(health.Check(u.String()))
		srv = append(srv, server)
	}

	balancer := &RoundRobinBalancer{servers: srv}
	balancer.HealthCheck()
	return balancer
}

func (b *RoundRobinBalancer) Next() *Server {
	for i := 0; i < len(b.servers); i++ {
		n := atomic.AddUint64(&b.counter, 1)
		idx := int(n % uint64(len(b.servers)))
		s := b.servers[idx]
		if s.Alive.Load() {
			return s
		}
	}
	return nil
}

func (b *RoundRobinBalancer) HealthCheck() {
	go func() {
		for {
			for _, s := range b.servers {
				s.Alive.Store(health.Check(s.URL.String()))
			}
			time.Sleep(5 * time.Second)
		}
	}()
}

