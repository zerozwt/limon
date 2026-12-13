package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/zerozwt/limon/monitor"
)

//go:embed web
var webRoot embed.FS
var embFS http.Handler = http.FileServerFS(webRoot)

type limonHandler bool

func (h limonHandler) ServeHTTP(rsp http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		rsp.WriteHeader(http.StatusBadRequest)
		return
	}
	if req.URL.Path == "/stat" {
		data := monitor.GetMonitorData()
		md, _ := json.Marshal(data)
		if data == nil {
			md = []byte("{}")
		}
		rsp.Header().Set("Content-Type", "application/json")
		rsp.Header().Set("Content-Length", fmt.Sprint(len(md)))
		rsp.WriteHeader(http.StatusOK)
		rsp.Write(md)
		return
	}
	req.URL.Path, _ = url.JoinPath("/web", req.URL.Path)
	embFS.ServeHTTP(rsp, req)
}

func waitSignal(done chan bool, server *http.Server) {
	ch_sig := make(chan os.Signal, 1)
	signal.Notify(ch_sig, syscall.SIGINT, syscall.SIGTERM)
	<-ch_sig
	server.Close()
	monitor.StopMonitorLoop()
	close(done)
}

func main() {
	host := ""
	port := 0
	dnsmasqConf := "/etc/dnsmasq.conf"
	flag.StringVar(&host, "host", "127.0.0.1", "web interface host")
	flag.IntVar(&port, "port", 8080, "web interface port")
	flag.StringVar(&dnsmasqConf, "dnsmasq_conf", "/etc/dnsmasq.conf", "default dnsmasq conf")
	flag.Parse()

	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: limonHandler(false),
	}

	runtime.GOMAXPROCS(runtime.NumCPU())

	ch_done := make(chan bool)
	go waitSignal(ch_done, server)

	monitor.SetDnsmasqConfFile(dnsmasqConf)
	monitor.StartMonitorLoop()
	server.ListenAndServe()

	<-ch_done
}
