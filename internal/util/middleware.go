package util

func Sandwich[T any](server T, middlewares ...func(client T) (T, error)) (T, error) {
	var err error
	for _, middleware := range middlewares {
		server, err = middleware(server)
		if err != nil {
			var zero T
			return zero, err
		}
	}
	return server, nil
}
