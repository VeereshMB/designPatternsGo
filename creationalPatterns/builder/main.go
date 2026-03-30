package main

import "fmt"

// the product
type serverConfig struct {
	host      string
	port      int
	timeout   int
	enableTls bool
	maxConn   int
}

// the builder
type serverConfigBuilder struct {
	config serverConfig
}

// builder methods step by step
func newServerConfigBuilder() *serverConfigBuilder {
	return &serverConfigBuilder{
		config: serverConfig{
			host:    "localhost",
			port:    8080,
			timeout: 50,
		},
	}
}

func (cb *serverConfigBuilder) enableTls(enable bool) *serverConfigBuilder {
	cb.config.enableTls = enable
	return cb
}

func (cb *serverConfigBuilder) maxConn(max int) *serverConfigBuilder {
	cb.config.maxConn = max
	return cb
}

// build method (final step)
func (cb *serverConfigBuilder) build() serverConfig {
	return cb.config
}

func main() {
	config := newServerConfigBuilder().enableTls(true).maxConn(100).build()
	fmt.Println("server config", config)
}
