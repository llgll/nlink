package traffic

import (
	"fmt"
	"net"
	"sync"

	"github.com/nlink/core/logger"
)

// RouteType 路由类型
type RouteType int

const (
	RouteLAN RouteType = iota // 局域网直连
	RouteP2P                  // P2P直连
	RouteRelay                // 中转
)

func (r RouteType) String() string {
	switch r {
	case RouteLAN:
		return "LAN"
	case RouteP2P:
		return "P2P"
	case RouteRelay:
		return "Relay"
	default:
		return "Unknown"
	}
}

// Scheduler 流量调度器
type Scheduler struct {
	lanChecker *LANDirect
	p2pRoute   *P2PRoute
	relay      *RelayFallback
	routeTable map[string]RouteType
	mu         sync.RWMutex
}

// NewScheduler 创建流量调度器
func NewScheduler() *Scheduler {
	return &Scheduler{
		lanChecker: NewLANDirect(),
		p2pRoute:   NewP2PRoute(),
		relay:      NewRelayFallback(),
		routeTable: make(map[string]RouteType),
	}
}

// Route 路由决策
func (s *Scheduler) Route(dstIP net.IP) (RouteType, error) {
	// 1. 检查局域网直连
	if s.lanChecker.IsReachable(dstIP) {
		s.setRoute(dstIP.String(), RouteLAN)
		return RouteLAN, nil
	}

	// 2. 检查P2P直连
	if s.p2pRoute.IsAvailable(dstIP) {
		s.setRoute(dstIP.String(), RouteP2P)
		return RouteP2P, nil
	}

	// 3. 兜底中转
	s.setRoute(dstIP.String(), RouteRelay)
	return RouteRelay, nil
}

// Send 发送数据
func (s *Scheduler) Send(dstIP net.IP, data []byte) error {
	routeType, err := s.Route(dstIP)
	if err != nil {
		return err
	}

	switch routeType {
	case RouteLAN:
		return s.lanChecker.Send(dstIP, data)
	case RouteP2P:
		return s.p2pRoute.Send(dstIP, data)
	case RouteRelay:
		return s.relay.Send(dstIP, data)
	default:
		return fmt.Errorf("unknown route type")
	}
}

// GetRouteType 获取路由类型
func (s *Scheduler) GetRouteType(dstIP string) RouteType {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.routeTable[dstIP]
}

func (s *Scheduler) setRoute(dstIP string, routeType RouteType) {
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.routeTable[dstIP]
	s.routeTable[dstIP] = routeType
	if old != routeType {
		logger.Infof("Route change: %s %s -> %s", dstIP, old, routeType)
	}
}
