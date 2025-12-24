// main.go
package main

func main() {
	cfg := initConfig()
	l := initLogger(cfg)
	service := initDatabase(cfg, l)
	defer service.Close()

	r := setupRouter(cfg, service, l)
	server := createHTTPServer(cfg, r)

	startServer(server, l, cfg.Server.Port)
	waitForShutdown(server, l)
}
