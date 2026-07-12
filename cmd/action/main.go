package main

import (
	"flag"
	"os"

	"git.kuainiujinke.com/ma/channel-service/internal/conf"
	"git.kuainiujinke.com/ma/channel-service/pkg/config"
	"git.kuainiujinke.com/ma/channel-service/pkg/ilog"
	_ "git.kuainiujinke.com/ma/channel-service/pkg/middleware/metrics"
	_ "git.kuainiujinke.com/ma/channel-service/pkg/middleware/tracing"
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	_ "go.uber.org/automaxprocs"
)

var (
	Name     = "channel"
	Version  string
	flagConf string
	id, _    = os.Hostname()
)

func init() {
	flag.StringVar(&flagConf, "conf", "./configs", "config path, eg: -conf config.yaml")
}

func newApp(_ *conf.Server, logger log.Logger, gs *grpc.Server, hs *http.Server) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(
			gs,
			hs,
		),
	)
}

func main() {
	flag.Parse()
	logger, closer := ilog.NewLogger(id, Name, ilog.WithLogPath("./logs"))
	defer closer.Close()

	var bc conf.Bootstrap
	if _, err := config.Load(&bc, config.WithFilePath(flagConf)); err != nil {
		panic(err)
	}

	app, cleanup, err := wireApp(bc.Server, bc.Data, bc.Business, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	if err = app.Run(); err != nil {
		panic(err)
	}
}
