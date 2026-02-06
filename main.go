package main

import (
	"context"
	"log"

	sdk "github.com/apito-io/go-apito-plugin-sdk"
)

func main() {
	log.Printf("🎯 [hc-scheduler-plugin] Starting Scheduler plugin...")
	plugin := sdk.Init("hc-scheduler-plugin", "1.0.0", "apito-plugin-key")
	statusType := sdk.NewObjectType("SchedulerStatus", "Scheduler plugin status").
		AddStringField("status", "Plugin status", false).
		AddStringField("version", "Plugin version", false).
		Build()
	plugin.RegisterQuery("getSchedulerStatus",
		sdk.ComplexObjectField("Get scheduler plugin status", statusType),
		func(ctx context.Context, rawArgs map[string]interface{}) (interface{}, error) {
			return map[string]interface{}{"status": "ready", "version": "1.0.0"}, nil
		})
	log.Printf("🚀 [hc-scheduler-plugin] Plugin ready")
	plugin.Serve()
}
