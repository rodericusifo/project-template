// Copyright 2025 Rodericus Ifo Krista
// SPDX-License-Identifier: MIT

package main

import (
	"crypto/tls"
	"fmt"
	"net"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"category-service/internal/pkg/config"
	"category-service/internal/pkg/constant"
	"category-service/internal/pkg/interceptor"
	"category-service/internal/pkg/util/loader"

	internal_domain_core_category_controller_http_grpc_handler "category-service/internal/domain/core/category/controller/http/grpc/handler"
	pb_category "category-service/internal/proto/category"
)

func init() {
	config.ConfigureLog()
	config.ConfigureVars()
	config.ConfigureCache(constant.REDIS, config.CacheDialects{
		Redis: config.CacheConfig[config.CacheRedisConfigOptions]{
			Enabled: config.GetVars().CacheRedisEnabled,
			Primary: config.CacheRedisConfigOptions{
				URL: config.GetVars().CacheRedisPrimaryURL,
			},
			Replica: config.CacheRedisConfigOptions{
				URL: config.GetVars().CacheRedisReplicaURL,
			},
		},
	})
	config.ConfigureDatabaseSQL(constant.POSTGRES, config.DatabaseSQLDialects{
		Postgres: config.DatabaseSQLConfig[config.DatabaseSQLPostgresConfigOptions]{
			Enabled: config.GetVars().DatabaseSQLPostgresEnabled,
			Primary: config.DatabaseSQLPostgresConfigOptions{
				DSN:               config.GetVars().DatabaseSQLPostgresPrimaryDSN,
				ConnectionTimeout: config.GetVars().DatabaseSQLPostgresPrimaryConnectionTimeout,
				MaxIdleConnection: config.GetVars().DatabaseSQLPostgresPrimaryMaxIdleConnection,
				MaxOpenConnection: config.GetVars().DatabaseSQLPostgresPrimaryMaxOpenConnection,
				DebugMode:         config.GetVars().DatabaseSQLPostgresPrimaryDebugMode,
			},
			Replica: config.DatabaseSQLPostgresConfigOptions{
				DSN:               config.GetVars().DatabaseSQLPostgresReplicaDSN,
				ConnectionTimeout: config.GetVars().DatabaseSQLPostgresReplicaConnectionTimeout,
				MaxIdleConnection: config.GetVars().DatabaseSQLPostgresReplicaMaxIdleConnection,
				MaxOpenConnection: config.GetVars().DatabaseSQLPostgresReplicaMaxOpenConnection,
				DebugMode:         config.GetVars().DatabaseSQLPostgresReplicaDebugMode,
			},
		},
	})
}

func main() {
	certificate, err := loader.LoadCert("/certs/service.crt", "/certs/service.key")
	if err != nil {
		config.GetLog().WithFields(logrus.Fields{
			"message": "failed to load server certificate and key",
			"detail":  err,
		}).Fatal("[MAIN]")
	}

	rootCAs, err := loader.LoadCA("/certs/ca.crt")
	if err != nil {
		config.GetLog().WithFields(logrus.Fields{
			"message": "failed to read CA certificate",
			"detail":  err,
		}).Fatal("[MAIN]")
	}

	creds := credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{certificate},
		ClientCAs:    rootCAs,
		ClientAuth:   tls.RequireAndVerifyClientCert,
	})

	server := grpc.NewServer(
		grpc.Creds(creds),
		grpc.ChainUnaryInterceptor(
			interceptor.UnaryGRPCLogger(),
			interceptor.UnaryGRPCError,
		),
	)

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)

	categoryHandler := internal_domain_core_category_controller_http_grpc_handler.InitCategoryHandler()
	pb_category.RegisterCategoryHandlerServer(server, categoryHandler)

	port := fmt.Sprintf(":%d", func() int {
		serverPort := config.GetVars().ServerPort
		if serverPort != 0 {
			return serverPort
		} else {
			return constant.DEFAULT_ENV_SERVER_PORT.(int)
		}
	}())
	listener, err := net.Listen("tcp", port)
	if err != nil {
		config.GetLog().WithFields(logrus.Fields{
			"message": "failed to listen",
			"detail":  err,
		}).Fatal("[MAIN]")
	}

	config.GetLog().WithFields(logrus.Fields{
		"message": fmt.Sprintf("🚀  gRPC server started successfully on port %s", port),
	}).Infoln("[MAIN]")
	if err := server.Serve(listener); err != nil {
		config.GetLog().WithFields(logrus.Fields{
			"message": "failed to serve",
			"detail":  err,
		}).Fatal("[MAIN]")
	}
}
