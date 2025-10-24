// Package main contains the main function of the app
package main

import (
	"venustre/core"
	"venustre/pkg/database"
)

func main() {
	server := core.New()

	conn := database.NewConnectionPool(server.Config().GetDatabases()...)
	defer conn.CloseConnections()

	server.Init()
}