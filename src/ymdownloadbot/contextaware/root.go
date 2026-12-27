package contextaware

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

type RootCtx struct {
	context.Context
	Cancel context.CancelFunc
}

func NewRootCtx() *RootCtx {
	rootCtx, cancelRootCtx := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	return new(RootCtx{
		Context: rootCtx,
		Cancel:  cancelRootCtx,
	})
}

func DIProvide() *RootCtx {
	return NewRootCtx()
}
