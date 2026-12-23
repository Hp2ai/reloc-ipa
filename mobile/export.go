package relocmobile

import (
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var mu sync.Mutex
var proxyLn, uiLn net.Listener

func Start() error {
	mu.Lock()
	defer mu.Unlock()
	if proxyLn != nil {
		return errors.New("already running")
	}
	home, _ := os.UserHomeDir()
	store := newStateStore(filepath.Join(home, "Documents", "reloc-state.json"), log.Printf)
	srv, err := newServer(serverConfig{logger: log.Default()}, store)
	if err != nil {
		return err
	}
	uiLn, err = net.Listen("tcp", "0.0.0.0:8464")
	if err != nil {
		return err
	}
	uiSrv := &http.Server{Handler: srv.uiHandler(), ReadHeaderTimeout: 10 * time.Second}
	go uiSrv.Serve(uiLn)
	proxyLn, err = net.Listen("tcp", "0.0.0.0:8463")
	if err != nil {
		uiLn.Close()
		uiLn = nil
		return err
	}
	go func() {
		for {
			conn, err := proxyLn.Accept()
			if err != nil {
				return
			}
			go srv.handleProxyConn(conn)
		}
	}()
	return nil
}

func Stop() {
	mu.Lock()
	defer mu.Unlock()
	if proxyLn != nil {
		proxyLn.Close()
		proxyLn = nil
	}
	if uiLn != nil {
		uiLn.Close()
		uiLn = nil
	}
}
