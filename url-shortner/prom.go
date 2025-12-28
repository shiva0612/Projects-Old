package main

import (
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	counter = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "no_of_url_shortened",
		Help: "",
	})
)

func run_prometheus() {

	reg := prometheus.NewRegistry()
	reg.MustRegister(counter)

	http.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	log.Println("running prometheus on port : " + PROM_PORT)
	http.ListenAndServe(":"+PROM_PORT, nil)
}
