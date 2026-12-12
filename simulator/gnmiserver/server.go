// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Consortium GARR

// Package gnmiserver serves simulated samples over gNMI Subscribe, using the
// sop-fiber-sensing YANG model:
//
//	/components/component[name=<channel>]/optical-channel/state/sop-samples/
//	    sample[timestamp=<ns>][subcarrier=<n>]/jones-matrix/<xx|xy|yx|yy>-<re|im>
//
// Every update carries the samples acquired since the previous one. Only STREAM
// (any stream mode) and ONCE subscriptions are supported; the subscribed paths
// are not filtered.
package gnmiserver

import (
	"context"
	"log"
	"strconv"
	"sync"
	"time"

	gnmipb "github.com/openconfig/gnmi/proto/gnmi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/ConsortiumGARR/sop-fiber-sensing/simulator/scenario"
)

var leafNames = [8]string{"xx-re", "xx-im", "xy-re", "xy-im", "yx-re", "yx-im", "yy-re", "yy-im"}

// Server is a gNMI target fed by a scenario generator.
type Server struct {
	gnmipb.UnimplementedGNMIServer

	mu   sync.Mutex
	subs map[chan []scenario.Batch]struct{}
	rate float64
}

// New returns a server; call Run to start producing samples.
func New(sampleRateHz float64) *Server {
	return &Server{subs: make(map[chan []scenario.Batch]struct{}), rate: sampleRateHz}
}

// Run produces a batch every interval until ctx is done and broadcasts it.
func (s *Server) Run(ctx context.Context, gen *scenario.Generator, interval time.Duration) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-tick.C:
			batches := gen.Until(now.UnixNano())
			s.mu.Lock()
			for ch := range s.subs {
				select {
				case ch <- batches:
				default:
					log.Printf("subscriber too slow: batch dropped")
				}
			}
			s.mu.Unlock()
		}
	}
}

// Capabilities advertises the sop-fiber-sensing model.
func (s *Server) Capabilities(context.Context, *gnmipb.CapabilityRequest) (*gnmipb.CapabilityResponse, error) {
	return &gnmipb.CapabilityResponse{
		SupportedModels: []*gnmipb.ModelData{
			{Name: "sop-fiber-sensing", Organization: "Consortium GARR", Version: "0.1.0"},
			{Name: "openconfig-terminal-device", Organization: "OpenConfig working group"},
		},
		SupportedEncodings: []gnmipb.Encoding{gnmipb.Encoding_PROTO, gnmipb.Encoding_JSON},
		GNMIVersion:        "0.10.0",
	}, nil
}

// Subscribe streams batches to the client.
func (s *Server) Subscribe(stream gnmipb.GNMI_SubscribeServer) error {
	req, err := stream.Recv()
	if err != nil {
		return err
	}
	list := req.GetSubscribe()
	if list == nil {
		return status.Error(codes.InvalidArgument, "first request must be a SubscriptionList")
	}
	mode := list.GetMode()
	if mode == gnmipb.SubscriptionList_POLL {
		return status.Error(codes.Unimplemented, "POLL subscriptions are not supported")
	}

	ch := make(chan []scenario.Batch, 16)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}()

	synced := false
	for {
		select {
		case <-stream.Context().Done():
			return nil
		case batches := <-ch:
			for _, b := range batches {
				if len(b.Samples) == 0 {
					continue
				}
				if err := stream.Send(&gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_Update{Update: notification(b)}}); err != nil {
					return err
				}
			}
			if !synced {
				synced = true
				if err := stream.Send(&gnmipb.SubscribeResponse{Response: &gnmipb.SubscribeResponse_SyncResponse{SyncResponse: true}}); err != nil {
					return err
				}
				if mode == gnmipb.SubscriptionList_ONCE {
					return nil
				}
			}
		}
	}
}

func notification(b scenario.Batch) *gnmipb.Notification {
	n := &gnmipb.Notification{
		Timestamp: time.Now().UnixNano(),
		Prefix: &gnmipb.Path{
			Target: b.Source,
			Elem: []*gnmipb.PathElem{
				{Name: "components"},
				{Name: "component", Key: map[string]string{"name": b.Channel}},
				{Name: "optical-channel"},
				{Name: "state"},
				{Name: "sop-samples"},
			},
		},
		Update: make([]*gnmipb.Update, 0, len(b.Samples)*8+1),
	}
	n.Update = append(n.Update, &gnmipb.Update{
		Path: &gnmipb.Path{Elem: []*gnmipb.PathElem{{Name: "subcarriers"}}},
		Val:  &gnmipb.TypedValue{Value: &gnmipb.TypedValue_UintVal{UintVal: uint64(b.Subcarriers)}},
	})
	for _, smp := range b.Samples {
		keys := map[string]string{"timestamp": strconv.FormatInt(smp.TimestampNs, 10), "subcarrier": strconv.Itoa(smp.Subcarrier)}
		vals := [8]float64{
			real(smp.J[0]), imag(smp.J[0]), real(smp.J[1]), imag(smp.J[1]),
			real(smp.J[2]), imag(smp.J[2]), real(smp.J[3]), imag(smp.J[3]),
		}
		for i, leaf := range leafNames {
			n.Update = append(n.Update, &gnmipb.Update{
				Path: &gnmipb.Path{Elem: []*gnmipb.PathElem{
					{Name: "sample", Key: keys},
					{Name: "jones-matrix"},
					{Name: leaf},
				}},
				Val: &gnmipb.TypedValue{Value: &gnmipb.TypedValue_DoubleVal{DoubleVal: vals[i]}},
			})
		}
	}
	return n
}
