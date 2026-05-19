package routes

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/kostixgym/waysfinder/internal/cache"
	"github.com/kostixgym/waysfinder/internal/stations"
	"github.com/kostixgym/waysfinder/internal/yandex"
)

const cacheTTL = 6 * time.Hour

var ErrInvalidArgument = errors.New("from, to, date are required")

type Service struct {
	yc    *yandex.Client
	cache *cache.Cache
	repo  *stations.Storage
}

func New(yc *yandex.Client, c *cache.Cache, repo *stations.Storage) *Service {
	return &Service{yc: yc, cache: c, repo: repo}
}

func (s *Service) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	if req.From == "" || req.To == "" || req.Date == "" {
		return nil, ErrInvalidArgument
	}

	key := cache.Key(req.From, req.To, req.Date)

	if cached, err := s.cache.Get(ctx, key); err == nil {
		var segments []*Segment
		if err := json.Unmarshal(cached, &segments); err == nil {
			fmt.Println("cache hit:", key)
			return &SearchResponse{Segments: segments, FromCache: true}, nil
		}
	} else if !errors.Is(err, cache.ErrMiss) {
		fmt.Fprintln(os.Stderr, "cache get:", err)
	}

	resp, err := s.yc.Search(ctx, req.From, req.To, req.Date)
	if err != nil {
		return nil, fmt.Errorf("yandex: %w", err)
	}

	segments := mapSegments(resp.Segments)

	payload, err := json.Marshal(segments)
	if err == nil {
		if err := s.cache.Set(ctx, key, payload, cacheTTL); err != nil {
			fmt.Fprintln(os.Stderr, "cache set:", err)
		}
	}

	return &SearchResponse{Segments: segments, FromCache: false}, nil
}

func (s *Service) ResolveCity(ctx context.Context, req *ResolveCityRequest) (*ResolveCityResponse, error) {
	if req.Query == "" {
		return nil, errors.New("query is required")
	}

	cands, err := s.repo.Resolve(ctx, req.Query)
	if err != nil {
		return nil, fmt.Errorf("resolve: %w", err)
	}

	out := &ResolveCityResponse{Candidates: make([]*CityCandidate, 0, len(cands))}
	for _, c := range cands {
		out.Candidates = append(out.Candidates, &CityCandidate{
			Code:       c.Code,
			Title:      c.Title,
			Region:     c.Region,
			Similarity: c.Similarity,
		})
	}
	return out, nil
}

func mapSegments(in []yandex.Segment) []*Segment {
	out := make([]*Segment, 0, len(in))
	for _, s := range in {
		out = append(out, buildSegment(s))
	}
	return out
}

func buildSegment(s yandex.Segment) *Segment {
	if s.HasTransfers {
		return buildWithTransfers(s)
	}
	return buildDirect(s)
}

func buildDirect(s yandex.Segment) *Segment {
	seg := &Segment{
		Departure: s.Departure,
		Arrival:   s.Arrival,
	}
	if s.From != nil {
		seg.FromTitle = s.From.Title
	}
	if s.To != nil {
		seg.ToTitle = s.To.Title
	}
	if s.Thread != nil {
		seg.TransportType = s.Thread.TransportType
		seg.Carrier = s.Thread.Carrier.Title
	}
	return seg
}

func buildWithTransfers(s yandex.Segment) *Segment {
	seg := &Segment{
		Departure:    s.Departure,
		Arrival:      s.Arrival,
		HasTransfers: true,
	}

	var pendingTransferPoint string
	for _, d := range s.Details {
		if d.IsTransfer {
			if d.TransferPoint != nil && d.TransferPoint.Title != "" {
				pendingTransferPoint = d.TransferPoint.Title
				seg.TransferPoints = append(seg.TransferPoints, pendingTransferPoint)
			}
			continue
		}
		if d.Thread == nil {
			continue
		}
		trip := &Trip{
			Departure:     d.Departure,
			Arrival:       d.Arrival,
			TransportType: d.Thread.TransportType,
			Carrier:       d.Thread.Carrier.Title,
			ThreadTitle:   d.Thread.Title,
			ThreadNumber:  d.Thread.Number,
			TransferPoint: pendingTransferPoint,
		}
		if d.From != nil {
			trip.FromTitle = d.From.Title
		}
		if d.To != nil {
			trip.ToTitle = d.To.Title
		}
		seg.Trips = append(seg.Trips, trip)
		pendingTransferPoint = ""
	}
	seg.Transfers = len(seg.TransferPoints)

	if len(seg.Trips) > 0 {
		seg.FromTitle = seg.Trips[0].FromTitle
		seg.ToTitle = seg.Trips[len(seg.Trips)-1].ToTitle
		seg.TransportType = seg.Trips[0].TransportType
		seg.Carrier = seg.Trips[0].Carrier
	}
	return seg
}
