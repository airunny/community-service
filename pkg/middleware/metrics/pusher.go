package metrics

import (
	"os"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/push"
)

type Pusher struct {
	*push.Pusher
	close chan struct{}
}

func (p *Pusher) Start() {
	go func() {
		ticker := time.NewTicker(time.Second * 5)
		for {
			select {
			case <-ticker.C:
				err := p.Push()
				if err != nil {
					log.Errorf("push error: %v", err)
				}
			case <-p.close:
				if err := p.Push(); err != nil {
					log.Errorf("push error: %v", err)
				}
				ticker.Stop()
				return
			}
		}
	}()
}

func (p *Pusher) Close() {
	close(p.close)
}

func NewPusher(url, user, passwd, serviceName string) *Pusher {
	var (
		reg     = prometheus.NewRegistry()
		podName = os.Getenv("POD_NAME")
	)
	reg.MustRegister(collectors.NewGoCollector())
	reg.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	reg.MustRegister(metricSeconds)
	reg.MustRegister(metricRequests)

	p := push.New(url, serviceName).
		Gatherer(reg).
		Grouping("service_name", serviceName)

	if podName != "" {
		p = p.Grouping("pod_name", podName)
	}
	if user != "" && passwd != "" {
		p = p.BasicAuth(user, passwd)
	}
	return &Pusher{
		Pusher: p,
		close:  make(chan struct{}),
	}
}
