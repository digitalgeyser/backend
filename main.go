package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

type UriMap struct {
	Method  string
	URI     string
	Handler gin.HandlerFunc
}

func apiVersion(c *gin.Context) {
	c.JSON(200, gin.H{"version": "0.0.1"})
}

var api = []UriMap{
	{Method: "GET", URI: "/api/version", Handler: apiVersion},
}

func main() {
	port := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	r := gin.Default()
	for _, route := range api {
		r.Handle(route.Method, route.URI, route.Handler)
	}

	done := make(chan error, 1)
	go func() {
		done <- r.Run(fmt.Sprintf(":%d", *port))
	}()

	log.Printf("server listening on port %d", *port)
	if err := <-done; err != nil {
		log.Fatalf("server error: %v", err)
	}
}
