// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

// Command sfs-simulator simulates Jones-matrix samples of fiber links.
//
//	sfs-simulator serve    -scenario s.yaml -listen :57400
//	sfs-simulator generate -scenario s.yaml -start 2026-01-01T00:00:00Z -duration 10m -out l0.jsonl
//
// serve streams samples over gNMI (sop-fiber-sensing YANG model) in real time.
// generate writes L0 rows of the specification as JSON lines, as fast as possible.
package main

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	gnmipb "github.com/openconfig/gnmi/proto/gnmi"
	"google.golang.org/grpc"

	"github.com/ConsortiumGARR/sop-fiber-sensing/simulator/gnmiserver"
	"github.com/ConsortiumGARR/sop-fiber-sensing/simulator/scenario"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "serve":
		serve(os.Args[2:])
	case "generate":
		generate(os.Args[2:])
	case "version":
		fmt.Println(version)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: sfs-simulator serve|generate|version [flags] (-h for flags)")
	os.Exit(2)
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	path := fs.String("scenario", "scenario.yaml", "scenario file")
	listen := fs.String("listen", ":57400", "gNMI listen address (plain gRPC, no TLS)")
	fs.Parse(args)

	sc, err := scenario.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	gen, err := scenario.NewGenerator(sc, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := gnmiserver.New(sc.SampleRateHz)
	go srv.Run(ctx, gen, time.Duration(sc.UpdateIntervalS*float64(time.Second)))

	lis, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	g := grpc.NewServer(grpc.MaxSendMsgSize(256 << 20))
	gnmipb.RegisterGNMIServer(g, srv)
	go func() {
		<-ctx.Done()
		g.GracefulStop()
	}()
	log.Printf("sfs-simulator %s: gNMI on %s, %d source(s), %.0f samples/s, updates every %.2f s",
		version, *listen, len(sc.Sources), sc.SampleRateHz, sc.UpdateIntervalS)
	if err := g.Serve(lis); err != nil {
		log.Fatal(err)
	}
}

type l0Row struct {
	TimestampNs       int64   `json:"timestamp_ns"`
	TimestampFallback bool    `json:"timestamp_fallback"`
	Source            string  `json:"source"`
	Channel           string  `json:"channel"`
	Subcarrier        int     `json:"subcarrier"`
	XXRe              float64 `json:"jones_xx_re"`
	XXIm              float64 `json:"jones_xx_im"`
	XYRe              float64 `json:"jones_xy_re"`
	XYIm              float64 `json:"jones_xy_im"`
	YXRe              float64 `json:"jones_yx_re"`
	YXIm              float64 `json:"jones_yx_im"`
	YYRe              float64 `json:"jones_yy_re"`
	YYIm              float64 `json:"jones_yy_im"`
}

func generate(args []string) {
	fs := flag.NewFlagSet("generate", flag.ExitOnError)
	path := fs.String("scenario", "scenario.yaml", "scenario file")
	start := fs.String("start", "2026-01-01T00:00:00Z", "time of the first sample, RFC 3339")
	duration := fs.Duration("duration", time.Minute, "simulated duration")
	out := fs.String("out", "-", "output file (.jsonl or .jsonl.gz), - for stdout")
	float32Values := fs.Bool("float32", true, "round Jones elements to float32, as many receivers report them")
	fs.Parse(args)

	sc, err := scenario.Load(*path)
	if err != nil {
		log.Fatal(err)
	}
	t0, err := time.Parse(time.RFC3339Nano, *start)
	if err != nil {
		log.Fatal(err)
	}
	gen, err := scenario.NewGenerator(sc, t0)
	if err != nil {
		log.Fatal(err)
	}

	var w io.Writer = os.Stdout
	if *out != "-" {
		f, err := os.Create(*out)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		w = f
		if strings.HasSuffix(*out, ".gz") {
			gz := gzip.NewWriter(f)
			defer gz.Close()
			w = gz
		}
	}
	bw := bufio.NewWriterSize(w, 1<<20)
	defer bw.Flush()
	enc := json.NewEncoder(bw)

	r := func(x float64) float64 {
		if *float32Values {
			return float64(float32(x))
		}
		return x
	}
	end := t0.Add(*duration).UnixNano()
	step := int64(sc.UpdateIntervalS * 1e9)
	rows := 0
	for t := t0.UnixNano() + step; ; t += step {
		if t > end {
			t = end
		}
		for _, b := range gen.Until(t) {
			for _, s := range b.Samples {
				j := s.J
				if err := enc.Encode(l0Row{
					TimestampNs: s.TimestampNs, Source: b.Source, Channel: b.Channel, Subcarrier: s.Subcarrier,
					XXRe: r(real(j[0])), XXIm: r(imag(j[0])), XYRe: r(real(j[1])), XYIm: r(imag(j[1])),
					YXRe: r(real(j[2])), YXIm: r(imag(j[2])), YYRe: r(real(j[3])), YYIm: r(imag(j[3])),
				}); err != nil {
					log.Fatal(err)
				}
				rows++
			}
		}
		if t >= end {
			break
		}
	}
	log.Printf("wrote %d L0 rows (%.0f s at %.0f Hz)", rows, math.Round(duration.Seconds()), sc.SampleRateHz)
}
