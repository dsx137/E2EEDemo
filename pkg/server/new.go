package server

import "github.com/dsx137/e2ee_demo/internal/util"

type Middleware = func(server Server) (Server, error)

func New(impl Server, middlewares ...Middleware) (Server, error) {
	return util.Sandwich[Server](impl, middlewares...)
}
