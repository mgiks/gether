package conncloser

type ConnCloser interface {
	CloseConn() error
}
