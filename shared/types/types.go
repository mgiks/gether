package types

type ConnCloser interface {
	CloseConn() error
}
