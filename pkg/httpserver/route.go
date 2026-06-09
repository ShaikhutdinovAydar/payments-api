package httpserver

type contextKey string

const RouteNameKey contextKey = "route_name"

func WithRouteName(route string) string {
	return route
}
