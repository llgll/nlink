package connection

// ConnState 连接状态
type ConnState int

const (
	StateInit ConnState = iota
	StateConnecting
	StateConnected
	StateOnline
	StateReconnecting
	StateDisconnected
)

func (s ConnState) String() string {
	switch s {
	case StateInit:
		return "Init"
	case StateConnecting:
		return "Connecting"
	case StateConnected:
		return "Connected"
	case StateOnline:
		return "Online"
	case StateReconnecting:
		return "Reconnecting"
	case StateDisconnected:
		return "Disconnected"
	default:
		return "Unknown"
	}
}
