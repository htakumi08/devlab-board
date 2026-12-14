package welcome

import "go.laravel.com/web"

const serviceName = "devlab-board-backend"

func Show(*web.Request) *web.Response {
	return web.JSON(map[string]string{"service": serviceName, "message": "backend is running"})
}

func Health(environment string) func(*web.Request) *web.Response {
	return func(*web.Request) *web.Response {
		return web.JSON(map[string]string{"status": "ok", "service": serviceName, "env": environment})
	}
}
