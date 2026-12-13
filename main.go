package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zerozwt/limon/monitor"
)

//go:embed web
var webRoot embed.FS
var embFS http.Handler

type limonHandler struct{}

func (h limonHandler) ServeHTTP(rsp http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		rsp.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if req.URL.Path == "/stat" {
		data := monitor.GetMonitorData()
		md, _ := json.Marshal(data)
		if data == nil {
			md = []byte("{}")
		}
		rsp.Header().Set("Content-Type", "application/json")
		rsp.Write(md)
		return
	}
	embFS.ServeHTTP(rsp, req)
}

func waitSignal(done chan struct{}, server *http.Server) {
	chSig := make(chan os.Signal, 1)
	signal.Notify(chSig, syscall.SIGINT, syscall.SIGTERM)
	<-chSig
	defer close(done)

	shutCtx, shutRelease := context.WithTimeout(context.Background(), time.Second*5)
	defer shutRelease()
	monitor.StopMonitorLoop()

	if err := server.Shutdown(shutCtx); err != nil {
		fmt.Println("http server shutdown failed: ", err.Error())
	}
}

func main() {
	var host string
	var port int
	var dnsmasqConf string
	flag.StringVar(&host, "host", "127.0.0.1", "web interface host")
	flag.IntVar(&port, "port", 8080, "web interface port")
	flag.StringVar(&dnsmasqConf, "dnsmasq_conf", "/etc/dnsmasq.conf", "default dnsmasq conf")
	flag.Parse()

	tmpFS, err := fs.Sub(webRoot, "web")
	if err != nil {
		fmt.Println("init fs failed: ", err.Error())
		return
	}
	embFS = http.FileServerFS(tmpFS)

	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", host, port),
		Handler: limonHandler{},
	}

	chDone := make(chan struct{})
	go waitSignal(chDone, server)

	monitor.SetDnsmasqConfFile(dnsmasqConf)
	monitor.StartMonitorLoop()
	if err = server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Println("http listen failed: ", err.Error())
		return
	}

	<-chDone
}
