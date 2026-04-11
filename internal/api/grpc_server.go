package api

import (
	"context"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/timestamppb"

	kernelpb "stockbroker-agent/proto/kernel"
)

// GRPCServer wraps the gRPC server and implements the Kernel service.
type GRPCServer struct {
	server      *grpc.Server
	listener    net.Listener
	kernelpb.UnimplementedKernelServer

	// Reference to kernel for stats
	kernel      KernelInterface
	startTime   time.Time
	version     string
	gitCommit   string
}

// KernelInterface defines the minimal interface needed for stats.
type KernelInterface interface {
	GetEventBusStats() EventBusStats
	GetPortfolioStats() PortfolioStats
	GetRiskStats() RiskStats
	GetAgentsCount() int
	GetOpenPositionsCount() int
	GetBrokerType() string
}

// EventBusStats is returned by the kernel.
type EventBusStats struct {
	PublishedCount  uint64
	DroppedCount    uint64
	SubscriberCount int
	EventsInFlight  int
}

// PortfolioStats is returned by the kernel.
type PortfolioStats struct {
	TotalEquity    float64
	CashBalance    float64
	BuyingPower    float64
	UnrealizedPnL  float64
}

// RiskStats is returned by the kernel.
type RiskStats struct {
	DailyDrawdownPct float64
	CircuitMode      string
	SizingMultiplier float64
}

// NewGRPCServer creates a new gRPC server.
func NewGRPCServer(addr string, k KernelInterface, version string) (*GRPCServer, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	gs := &GRPCServer{
		server:    grpc.NewServer(),
		listener:  listener,
		kernel:    k,
		startTime: time.Now(),
		version:   version,
	}

	// Register the Kernel service
	kernelpb.RegisterKernelServer(gs.server, gs)

	// Register health check service
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(gs.server, healthServer)
	healthServer.SetServingStatus("kernel.Kernel", grpc_health_v1.HealthCheckResponse_SERVING)

	// Register reflection for gRPC debugging (useful for grpcurl)
	reflection.Register(gs.server)

	return gs, nil
}

// Start boots the gRPC server and blocks until context is done.
func (gs *GRPCServer) Start(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		gs.server.GracefulStop()
	}()

	if err := gs.server.Serve(gs.listener); err != nil && err != grpc.ErrServerStopped {
		return fmt.Errorf("gRPC server error: %w", err)
	}
	return nil
}

// Stop gracefully shuts down the gRPC server.
func (gs *GRPCServer) Stop(timeout time.Duration) error {
	done := make(chan struct{})
	go func() {
		gs.server.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		gs.server.Stop()
		return fmt.Errorf("gRPC server stop timeout after %v", timeout)
	}
}

// GetVersion returns the kernel version.
func (gs *GRPCServer) GetVersion(ctx context.Context, req *kernelpb.VersionRequest) (*kernelpb.VersionResponse, error) {
	return &kernelpb.VersionResponse{
		Version:       gs.version,
		KernelVersion: "1.0",
		GitCommit:     gs.gitCommit,
		BuildTime:     time.Now().Format(time.RFC3339),
	}, nil
}

// GetStatus returns the kernel status.
func (gs *GRPCServer) GetStatus(ctx context.Context, req *kernelpb.StatusRequest) (*kernelpb.StatusResponse, error) {
	uptime := time.Since(gs.startTime)
	eventBusStats := gs.kernel.GetEventBusStats()

	return &kernelpb.StatusResponse{
		Status:                       kernelpb.StatusResponse_RUNNING,
		StartTime:                    timestamppb.New(gs.startTime),
		UptimeSeconds:                fmt.Sprintf("%d", int64(uptime.Seconds())),
		EventBusStatsPublished:       int64(eventBusStats.PublishedCount),
		EventBusStatsDropped:         int64(eventBusStats.DroppedCount),
		EventBusSubscribers:          int32(eventBusStats.SubscriberCount),
		AgentsRunning:                int32(gs.kernel.GetAgentsCount()),
		BrokerType:                   gs.kernel.GetBrokerType(),
	}, nil
}

// GetStats returns detailed statistics about the kernel.
func (gs *GRPCServer) GetStats(ctx context.Context, req *kernelpb.StatsRequest) (*kernelpb.StatsResponse, error) {
	eventBusStats := gs.kernel.GetEventBusStats()
	portfolioStats := gs.kernel.GetPortfolioStats()
	riskStats := gs.kernel.GetRiskStats()

	return &kernelpb.StatsResponse{
		EventBus: &kernelpb.StatsResponse_EventBusStats{
			Published:      uint64(eventBusStats.PublishedCount),
			Dropped:        uint64(eventBusStats.DroppedCount),
			Subscribers:    int32(eventBusStats.SubscriberCount),
			EventsInFlight: int32(eventBusStats.EventsInFlight),
		},
		Portfolio: &kernelpb.StatsResponse_PortfolioStats{
			TotalEquity:    portfolioStats.TotalEquity,
			CashBalance:    portfolioStats.CashBalance,
			BuyingPower:    portfolioStats.BuyingPower,
			UnrealizedPnl:  portfolioStats.UnrealizedPnL,
		},
		Risk: &kernelpb.StatsResponse_RiskStats{
			DailyDrawdownPct: riskStats.DailyDrawdownPct,
			CircuitMode:      riskStats.CircuitMode,
			SizingMultiplier: riskStats.SizingMultiplier,
		},
		OpenPositions: int32(gs.kernel.GetOpenPositionsCount()),
		AgentsCount:   int32(gs.kernel.GetAgentsCount()),
	}, nil
}

// Addr returns the listener address.
func (gs *GRPCServer) Addr() string {
	return gs.listener.Addr().String()
}
