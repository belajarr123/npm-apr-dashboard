package main

import (
	"crypto/tls"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/opensearch-project/opensearch-go/v2"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"golang.org/x/time/rate"

	"backend/internal/config"
	overviewCache "backend/internal/overview/cache"

	overviewHandler "backend/internal/overview/handler"
	overviewRepo "backend/internal/overview/repository"
	overviewService "backend/internal/overview/service"

	activeThreatsCache "backend/internal/active-threats/cache"
	activeThreatsHandler "backend/internal/active-threats/handler"
	activeThreatsRepo "backend/internal/active-threats/repository"
	activeThreatsService "backend/internal/active-threats/service"

	threatTimelineCache "backend/internal/threat-timeline/cache"
	threatTimelineHandler "backend/internal/threat-timeline/handler"
	threatTimelineRepo "backend/internal/threat-timeline/repository"
	threatTimelineService "backend/internal/threat-timeline/service"

	threatIntelligenceCache "backend/internal/threat-intelligence/cache"
	threatIntelligenceHandler "backend/internal/threat-intelligence/handler"
	threatIntelligenceRepo "backend/internal/threat-intelligence/repository"
	threatIntelligenceService "backend/internal/threat-intelligence/service"

	// mitre-attack lama DIHAPUS — digantikan oleh mitre_attack_detail di bawah
	// mitreCache   "backend/internal/mitre-attack/cache"
	// mitreHandler "backend/internal/mitre-attack/handler"
	// mitreRepo    "backend/internal/mitre-attack/repository"
	// mitreService "backend/internal/mitre-attack/service"

	eventAnalysisCache "backend/internal/event-analysis/cache"
	eventAnalysisHandler "backend/internal/event-analysis/handler"
	eventAnalysisRepo "backend/internal/event-analysis/repository"
	eventAnalysisService "backend/internal/event-analysis/service"

	eventCorrelationCache "backend/internal/event-correlation/cache"
	eventCorrelationHandler "backend/internal/event-correlation/handler"
	eventCorrelationRepo "backend/internal/event-correlation/repository"
	eventCorrelationService "backend/internal/event-correlation/service"

	activeIncidentsCache "backend/internal/active-incidents/cache"
	activeIncidentsHandler "backend/internal/active-incidents/handler"
	activeIncidentsRepo "backend/internal/active-incidents/repository"
	activeIncidentsService "backend/internal/active-incidents/service"

	irHandler "backend/internal/incident-response/handler"
	irRepo "backend/internal/incident-response/repository"
	irService "backend/internal/incident-response/service"

	bandwidthAnalysisCache "backend/internal/bandwidth-analysis/cache"
	bandwidthAnalysisHandler "backend/internal/bandwidth-analysis/handler"
	bandwidthAnalysisRepo "backend/internal/bandwidth-analysis/repository"
	bandwidthAnalysisService "backend/internal/bandwidth-analysis/service"

	latencyCache "backend/internal/latency/cache"
	latencyHandler "backend/internal/latency/handler"
	latencyRepo "backend/internal/latency/repository"
	latencyService "backend/internal/latency/service"

	// Flow Analysis
	flowCache "backend/internal/flow-analysis/cache"
	flowHandler "backend/internal/flow-analysis/handler"
	flowRepo "backend/internal/flow-analysis/repository"
	flowService "backend/internal/flow-analysis/service"

	topTalkerCache "backend/internal/top-talker/cache"
	topTalkerCB "backend/internal/top-talker/circuitbreaker"
	topTalkerHandler "backend/internal/top-talker/handler"
	topTalkerRepo "backend/internal/top-talker/repository"
	topTalkerService "backend/internal/top-talker/service"

	protocolDistHandler "backend/internal/protocol-distribution/handler"
	protocolDistRepo "backend/internal/protocol-distribution/repository"
	protocolDistService "backend/internal/protocol-distribution/service"

	packetLossCache "backend/internal/packet-loss/cache"
	packetLossHandler "backend/internal/packet-loss/handler"
	packetLossRepo "backend/internal/packet-loss/repository"
	packetLossService "backend/internal/packet-loss/service"

	responseTimeCache "backend/internal/response-time/cache"
	responseTimeHandler "backend/internal/response-time/handler"
	responseTimeRepo "backend/internal/response-time/repository"
	responseTimeService "backend/internal/response-time/service"

	transactionTracingHandler "backend/internal/transaction-tracing/handler"
	transactionTracingRepo "backend/internal/transaction-tracing/repository"
	transactionTracingService "backend/internal/transaction-tracing/service"

	errorRateCache "backend/internal/error-rate/cache"
	errorRateCB "backend/internal/error-rate/circuitbreaker"
	errorRateHandler "backend/internal/error-rate/handler"
	errorRateRepo "backend/internal/error-rate/repository"
	errorRateService "backend/internal/error-rate/service"

	databasePerformanceCache "backend/internal/database-performance/cache"
	databasePerformanceHandler "backend/internal/database-performance/handler"
	databasePerformanceRepo "backend/internal/database-performance/repository"
	databasePerformanceService "backend/internal/database-performance/service"

	apmCache "backend/internal/apm-dashboard/cache"
	apmHandler "backend/internal/apm-dashboard/handler"
	apmRepo "backend/internal/apm-dashboard/repository"
	apmService "backend/internal/apm-dashboard/service"

	cpuUsageHandler "backend/internal/cpu-usage/handler"
	cpuUsageRepo "backend/internal/cpu-usage/repository"
	cpuUsageService "backend/internal/cpu-usage/service"

	memoryUsageHandler "backend/internal/memory-usage/handler"
	memoryUsageRepo "backend/internal/memory-usage/repository"
	memoryUsageService "backend/internal/memory-usage/service"

	networkOverviewHandler "backend/internal/network-overview/handler"
	networkOverviewRepo "backend/internal/network-overview/repository"
	networkOverviewService "backend/internal/network-overview/service"

	networkMappingCache "backend/internal/network-mapping/cache"
	networkMappingCB "backend/internal/network-mapping/circuitbreaker"
	networkMappingHandler "backend/internal/network-mapping/handler"
	networkMappingRepo "backend/internal/network-mapping/repository"
	networkMappingService "backend/internal/network-mapping/service"

	assetInventoryHandler "backend/internal/asset-inventory/handler"
	assetInventoryRepo "backend/internal/asset-inventory/repository"
	assetInventoryService "backend/internal/asset-inventory/service"

	geoHandler "backend/internal/geolocation/handler"
	geoRepo "backend/internal/geolocation/repository"
	geoService "backend/internal/geolocation/service"
	geoCache "backend/internal/geolocation/cache"
	geoCB "backend/internal/geolocation/circuitbreaker"

	ipReputationCache "backend/internal/ip-reputation/cache"
	ipReputationCB "backend/internal/ip-reputation/circuitbreaker"
	ipReputationHandler "backend/internal/ip-reputation/handler"
	ipReputationRepo "backend/internal/ip-reputation/repository"
	ipReputationService "backend/internal/ip-reputation/service"

	asnHandler "backend/internal/asn-tracking/handler"
	asnRepo "backend/internal/asn-tracking/repository"
	asnService "backend/internal/asn-tracking/service"

	dpiCache "backend/internal/dpi/cache"
	dpiCB "backend/internal/dpi/circuitbreaker"
	dpiHandler "backend/internal/dpi/handler"
	dpiRepo "backend/internal/dpi/repository"
	dpiService "backend/internal/dpi/service"

	sessionHandler "backend/internal/session-analysis/handler"
	sessionRepo "backend/internal/session-analysis/repository"
	sessionService "backend/internal/session-analysis/service"

	anomalyHandler "backend/internal/anomaly/handler"
	anomalyRepo "backend/internal/anomaly/repository"
	anomalyService "backend/internal/anomaly/service"
	anomalyCache "backend/internal/anomaly/cache"
	anomalyCB "backend/internal/anomaly/circuitbreaker"

	recordsCache "backend/internal/records/cache"
	recordsHandler "backend/internal/records/handler"
	recordsRepo "backend/internal/records/repository"
	recordsService "backend/internal/records/service"

	//Deklarasi Detail
	blockedIPsCache   "backend/internal/blocked_ips_detail/cache"
	blockedIPsHandler "backend/internal/blocked_ips_detail/handler"
	blockedIPsRepo    "backend/internal/blocked_ips_detail/repository"
	blockedIPsService "backend/internal/blocked_ips_detail/service"

	criticalIncidentsCache   "backend/internal/critical_incidents_detail/cache"
	criticalIncidentsHandler "backend/internal/critical_incidents_detail/handler"
	criticalIncidentsRepo    "backend/internal/critical_incidents_detail/repository"
	criticalIncidentsService "backend/internal/critical_incidents_detail/service"

	eventsDetailCache   "backend/internal/events_detail/cache"
	eventsDetailHandler "backend/internal/events_detail/handler"
	eventsDetailRepo    "backend/internal/events_detail/repository"
	eventsDetailService "backend/internal/events_detail/service"

	// MITRE ATT&CK — satu-satunya handler, menangani matrix + drill-down alerts
	// GET /api/mitre-attack        → matrix view
	// GET /api/mitre-attack/alerts → drill-down per technique
	// GET /api/mitre-attack/health → health check
	mitreDetailCache   "backend/internal/mitre_attack_detail/cache"
	mitreDetailHandler "backend/internal/mitre_attack_detail/handler"
	mitreDetailRepo    "backend/internal/mitre_attack_detail/repository"
	mitreDetailService "backend/internal/mitre_attack_detail/service"

	responseTimeDetailCache   "backend/internal/response_time_detail/cache"
	responseTimeDetailHandler "backend/internal/response_time_detail/handler"
	responseTimeDetailRepo    "backend/internal/response_time_detail/repository"
	responseTimeDetailService "backend/internal/response_time_detail/service"

	threatsDetailCache   "backend/internal/threats_detail/cache"
	threatsDetailHandler "backend/internal/threats_detail/handler"
	threatsDetailRepo    "backend/internal/threats_detail/repository"
	threatsDetailService "backend/internal/threats_detail/service"

	throughputCache   "backend/internal/throughput_detail/cache"
	throughputHandler "backend/internal/throughput_detail/handler"
	throughputRepo    "backend/internal/throughput_detail/repository"
	throughputService "backend/internal/throughput_detail/service"

	uniqueIPsCache   "backend/internal/unique_ips_detail/cache"
	uniqueIPsHandler "backend/internal/unique_ips_detail/handler"
	uniqueIPsRepo    "backend/internal/unique_ips_detail/repository"
	uniqueIPsService "backend/internal/unique_ips_detail/service"

	eventsHourCache   "backend/internal/events_hour_detail/cache"
	eventsHourHandler "backend/internal/events_hour_detail/handler"
	eventsHourRepo    "backend/internal/events_hour_detail/repository"
	eventsHourService "backend/internal/events_hour_detail/service"

	eventCorrCache   "backend/internal/event_correlation_detail/cache"
	eventCorrHandler "backend/internal/event_correlation_detail/handler"
	eventCorrRepo    "backend/internal/event_correlation_detail/repository"
	eventCorrService "backend/internal/event_correlation_detail/service"
)

func main() {
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg := config.Load()

	// 1. Initialize Clients
	osClient, err := opensearch.NewClient(opensearch.Config{
		Addresses: []string{cfg.OpenSearchHost},
		Username:  cfg.OpenSearchUsername,
		Password:  cfg.OpenSearchPassword,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	})
	if err != nil {
		logger.Fatal("failed to init opensearch", zap.Error(err))
	}

	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer redisClient.Close()

	// 2. Initialize Echo and Global Middleware
	e := echo.New()
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000", "http://localhost:5173", "http://localhost:5174", "http://localhost:8080"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
	}))
	e.Use(middleware.Gzip())
	e.Use(middleware.Recover())
	e.Use(rateLimiter(100, 50))

	e.GET("/liveness", func(c echo.Context) error {
		return c.String(http.StatusOK, "OK")
	})

	api := e.Group("/api")

	// 3. Initialize Modules and Handlers

	// Overview module
	overviewRepository := overviewRepo.NewOverviewRepositoryImpl(osClient)
	cacheSvc := overviewCache.NewOverviewCache(redisClient, logger)
	overviewSvc := overviewService.NewOverviewService(overviewRepository, cacheSvc, logger)
	overviewH := overviewHandler.NewOverviewHandler(overviewSvc, logger)
	overviewH.RegisterRoutes(api)

	// Active Threats
	activeThreatsC := activeThreatsCache.NewActiveThreatsCache(redisClient, logger)
	activeThreatsRepository := activeThreatsRepo.NewActiveThreatsRepository(osClient)
	activeThreatsSvc := activeThreatsService.NewActiveThreatsService(activeThreatsRepository, activeThreatsC, logger)
	activeThreatsH := activeThreatsHandler.NewActiveThreatsHandler(activeThreatsSvc, logger)
	activeThreatsH.RegisterRoutes(api)

	// Threat Timeline
	threatTimelineC := threatTimelineCache.NewThreatTimelineCache(redisClient, logger)
	threatTimelineRepository := threatTimelineRepo.NewThreatTimelineRepository(osClient)
	threatTimelineSvc := threatTimelineService.NewThreatTimelineService(threatTimelineRepository, threatTimelineC, logger)
	threatTimelineH := threatTimelineHandler.NewThreatTimelineHandler(threatTimelineSvc, logger)
	threatTimelineH.RegisterRoutes(api)

	// Threat Intelligence
	threatIntelligenceC := threatIntelligenceCache.NewThreatIntelligenceCache(redisClient, logger)
	threatIntelligenceRepository := threatIntelligenceRepo.NewThreatIntelligenceRepository(osClient)
	threatIntelligenceSvc := threatIntelligenceService.NewThreatIntelligenceService(threatIntelligenceRepository, threatIntelligenceC, logger)
	threatIntelligenceH := threatIntelligenceHandler.NewThreatIntelligenceHandler(threatIntelligenceSvc, logger)
	threatIntelligenceH.RegisterRoutes(api)

	// MITRE ATT&CK lama DIHAPUS — route konflik dengan mitre_attack_detail
	// mitreC := mitreCache.NewMitreAttackCache(redisClient, logger)
	// mitRepo := mitreRepo.NewMitreAttackRepository(osClient)
	// mitService := mitreService.NewMitreAttackService(mitRepo, mitreC, logger)
	// mitHandler := mitreHandler.NewMitreAttackHandler(mitService, logger)
	// mitHandler.RegisterRoutes(api)

	// Event Analysis
	eventAnalysisC := eventAnalysisCache.NewEventAnalysisCache(redisClient, logger)
	eventAnalysisRepository := eventAnalysisRepo.NewEventAnalysisRepository(osClient)
	eventAnalysisSvc := eventAnalysisService.NewEventAnalysisService(eventAnalysisRepository, eventAnalysisC, logger)
	eventAnalysisH := eventAnalysisHandler.NewEventAnalysisHandler(eventAnalysisSvc, logger)
	eventAnalysisH.RegisterRoutes(api)

	// Event Correlation
	eventCorrelationC := eventCorrelationCache.NewEventCorrelationCache(redisClient, logger)
	eventCorrelationRepository := eventCorrelationRepo.NewEventCorrelationRepository(osClient)
	eventCorrelationSvc := eventCorrelationService.NewEventCorrelationService(eventCorrelationRepository, eventCorrelationC, logger)
	eventCorrelationH := eventCorrelationHandler.NewEventCorrelationHandler(eventCorrelationSvc, logger)
	eventCorrelationH.RegisterRoutes(api)

	// Active Incidents
	activeIncidentsC := activeIncidentsCache.NewActiveIncidentCache(redisClient, logger)
	activeIncidentsRepository := activeIncidentsRepo.NewActiveIncidentRepository(osClient)
	activeIncidentsSvc := activeIncidentsService.NewActiveIncidentService(activeIncidentsRepository, activeIncidentsC, logger)
	activeIncidentsH := activeIncidentsHandler.NewActiveIncidentHandler(activeIncidentsSvc, logger)
	activeIncidentsH.RegisterRoutes(api)

	// Incident Response
	irRepository := irRepo.NewIncidentResponseRepository(osClient)
	irSvc := irService.NewIncidentResponseService(irRepository)
	irHdl := irHandler.NewIncidentResponseHandler(irSvc)
	irHdl.RegisterRoutes(e)

	// Bandwidth Analysis
	bandwidthAnalysisC := bandwidthAnalysisCache.NewBandwidthAnalysisCache(redisClient, logger)
	bandwidthAnalysisRepository := bandwidthAnalysisRepo.NewBandwidthAnalysisRepository(osClient)
	bandwidthAnalysisSvc := bandwidthAnalysisService.NewBandwidthAnalysisService(bandwidthAnalysisRepository, bandwidthAnalysisC, logger)
	bandwidthAnalysisH := bandwidthAnalysisHandler.NewBandwidthAnalysisHandler(bandwidthAnalysisSvc, logger)
	api.GET("/bandwidth-analysis", bandwidthAnalysisH.GetBandwidthAnalysis)

	// Latency
	latencyC := latencyCache.NewLatencyCache(redisClient, logger)
	latRepo := latencyRepo.NewLatencyRepository(osClient)
	latService := latencyService.NewLatencyService(latRepo, latencyC, logger)
	latHandler := latencyHandler.NewLatencyHandler(latService, logger)
	api.GET("/latency", latHandler.GetLatency)

	// Flow Analysis
	flowAnalysisC := flowCache.NewFlowAnalysisCache(redisClient, logger)
	flowAnalysisRepository := flowRepo.NewFlowAnalysisRepository(osClient)
	flowAnalysisService := flowService.NewFlowAnalysisService(flowAnalysisRepository, flowAnalysisC, logger)
	flowAnalysisHandler := flowHandler.NewFlowAnalysisHandler(flowAnalysisService, logger)
	flowAnalysisHandler.RegisterRoutes(api.Group("/flow-analysis"))

	// Top Talker
	topTalkerC := topTalkerCache.NewTopTalkerCache(redisClient, logger)
	topTalkerCBConfig := topTalkerCB.Config{
		MaxRequests: 3,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts topTalkerCB.Counts) bool {
			return counts.ConsecutiveFailures > 3
		},
	}
	topTalkerCircuitBreaker := topTalkerCB.NewCircuitBreaker("top-talker", topTalkerCBConfig, logger)
	topTalkerRepository := topTalkerRepo.NewTopTalkerRepository(osClient)
	topTalkerSvc := topTalkerService.NewTopTalkerService(topTalkerRepository, topTalkerC, topTalkerCircuitBreaker, logger)
	topTalkerH := topTalkerHandler.NewTopTalkerHandler(topTalkerSvc, logger)
	api.GET("/top-talker", func(c echo.Context) error {
		topTalkerH.GetTopTalker(c.Response(), c.Request())
		return nil
	})

	// Protocol Distribution
	protocolDistRepository := protocolDistRepo.NewProtocolDistributionRepository(osClient)
	protocolDistSvc := protocolDistService.NewProtocolDistributionService(protocolDistRepository)
	protocolDistH := protocolDistHandler.NewProtocolDistributionHandler(protocolDistSvc)
	api.GET("/protocol-distribution", func(c echo.Context) error {
		protocolDistH.GetProtocolDistribution(c.Response(), c.Request())
		return nil
	})

	// Packet Loss
	packetLossCache := packetLossCache.NewPacketLossCache(redisClient, logger)
	packetLossRepository := packetLossRepo.NewPacketLossRepository(osClient)
	packetLossSvc := packetLossService.NewPacketLossService(packetLossRepository, packetLossCache, logger)
	packetLossH := packetLossHandler.NewPacketLossHandler(packetLossSvc, logger)
	api.GET("/packet-loss", packetLossH.GetPacketLoss)

	// Response Time
	responseTimeC := responseTimeCache.NewResponseTimeCache(redisClient, logger)
	responseTimeRepository := responseTimeRepo.NewResponseTimeRepository(osClient, logger)
	responseTimeSvc := responseTimeService.NewResponseTimeService(responseTimeRepository, responseTimeC, logger)
	responseTimeH := responseTimeHandler.NewResponseTimeHandler(responseTimeSvc, logger)
	responseTimeH.RegisterRoutes(api)
	api.GET("/response-time", responseTimeH.GetResponseTime)

	// Transaction Tracing
	ttRepo := transactionTracingRepo.NewTransactionTracingRepository(osClient)
	ttService := transactionTracingService.NewTransactionTracingService(ttRepo)
	ttHandler := transactionTracingHandler.NewTransactionTracingHandler(ttService)
	tracing := api.Group("/transaction-tracing")
	tracing.GET("/dashboard", ttHandler.GetDashboard)
	tracing.GET("/stats", ttHandler.GetTraceStats)
	tracing.POST("/search", ttHandler.SearchTraces)
	tracing.GET("/traces/:traceId", ttHandler.GetTraceDetails)
	tracing.GET("/dependencies", ttHandler.GetServiceDependencies)
	tracing.GET("/distribution", ttHandler.GetDurationDistribution)

	// Error Rate
	errorRateC := errorRateCache.NewErrorRateCache(redisClient, logger)
	errorRateCBConfig := errorRateCB.Config{
		MaxRequests: 3,
		Interval:    60 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts errorRateCB.Counts) bool {
			return counts.ConsecutiveFailures > 3
		},
	}
	errorRateCircuitBreaker := errorRateCB.NewCircuitBreaker("error-rate", errorRateCBConfig, logger)
	erRepo := errorRateRepo.NewErrorRateRepository(osClient, logger)
	erService := errorRateService.NewErrorRateService(erRepo, errorRateC, errorRateCircuitBreaker, logger)
	erHandler := errorRateHandler.NewErrorRateHandler(erService, logger)
	api.GET("/error-rate", erHandler.GetErrorRate)

	// Database Performance
	dbPerfCache := databasePerformanceCache.NewDatabasePerformanceCache(redisClient, logger)
	dbPerfRepo := databasePerformanceRepo.NewDatabasePerformanceRepository(osClient, logger, "ndr-zeek-*")
	dbPerfService := databasePerformanceService.NewDatabasePerformanceService(dbPerfRepo, dbPerfCache, logger)
	dbPerfHandler := databasePerformanceHandler.NewDatabasePerformanceHandler(dbPerfService, logger)
	dbPerfHandler.RegisterRoutes(api.Group("/database-performance"))

	// APM Dashboard
	apmC := apmCache.NewAPMCache(redisClient, logger)
	apmRepository := apmRepo.NewAPMRepository(osClient)
	apmSvc := apmService.NewAPMService(apmRepository, apmC, logger)
	apmH := apmHandler.NewAPMHandlerEcho(apmSvc, logger)
	apmH.RegisterRoutes(api)

	// CPU Usage
	cpuUsageRepository := cpuUsageRepo.NewCPUUsageRepository(osClient)
	cpuUsageSvc := cpuUsageService.NewCPUUsageService(cpuUsageRepository)
	cpuUsageH := cpuUsageHandler.NewCPUUsageHandler(cpuUsageSvc)
	api.GET("/cpu-usage", cpuUsageH.GetCPUUsage)

	// Memory Usage
	memoryUsageRepository := memoryUsageRepo.NewMemoryUsageRepository(osClient)
	memoryUsageSvc := memoryUsageService.NewMemoryUsageService(memoryUsageRepository)
	memoryUsageH := memoryUsageHandler.NewMemoryUsageHandler(memoryUsageSvc)
	api.GET("/memory-usage", memoryUsageH.GetMemoryUsage)

	// Network Overview
	networkOverviewRepository := networkOverviewRepo.NewNetworkOverviewRepository(osClient)
	networkOverviewSvc := networkOverviewService.NewNetworkOverviewService(networkOverviewRepository)
	networkOverviewHdl := networkOverviewHandler.NewNetworkOverviewHandler(networkOverviewSvc)
	networkOverviewHdl.RegisterRoutes(api)

	// Network Mapping
	networkMappingRepository := networkMappingRepo.NewNetworkMappingRepository(osClient)
	networkMappingC := networkMappingCache.NewNetworkMappingCache(redisClient, logger)
	networkMappingCircuitBreaker := networkMappingCB.NewCircuitBreaker(10, 60*time.Second)
	networkMappingSvc := networkMappingService.NewNetworkMappingService(networkMappingRepository, networkMappingC, networkMappingCircuitBreaker, logger)
	networkMappingHdl := networkMappingHandler.NewNetworkMappingHandler(networkMappingSvc, logger)
	networkMappingHdl.RegisterRoutes(api)

	assetInvRepo := assetInventoryRepo.NewAssetInventoryRepository(osClient)
	assetInvService := assetInventoryService.NewAssetInventoryService(assetInvRepo)
	assetInvHandler := assetInventoryHandler.NewAssetInventoryHandler(assetInvService)
	assetInvHandler.RegisterRoutes(api)

	geoRepository := geoRepo.NewGeolocationRepository(osClient)
	geoCache := geoCache.NewGeolocationCache(5 * time.Minute)
	geoCB := geoCB.NewCircuitBreaker(5, 30*time.Second)
	geoService := geoService.NewGeolocationService(
		geoRepository,
		geoCache,
		geoCB,
	)
	geoHdl := geoHandler.NewGeolocationHandler(geoService, logger)
	geoHdl.RegisterRoutes(api)

	ipReputationC := ipReputationCache.NewIPReputationCache(redisClient, logger)
	ipReputationCircuitBreaker := ipReputationCB.NewCircuitBreaker(3, 30*time.Second)
	ipReputationRepository := ipReputationRepo.NewIPReputationRepository(osClient)
	ipReputationSvc := ipReputationService.NewIPReputationService(
		ipReputationRepository,
		ipReputationC,
		ipReputationCircuitBreaker,
		logger,
	)
	ipReputationH := ipReputationHandler.NewIPReputationHandler(ipReputationSvc, logger)
	ipReputationH.RegisterRoutes(api)

	asnRepo := asnRepo.NewASNTrackingRepository(osClient)
	asnService := asnService.NewASNTrackingService(asnRepo)
	asnHandler := asnHandler.NewASNTrackingHandler(asnService)
	asnHandler.RegisterRoutes(api)

	// DPI
	dpiRepository := dpiRepo.NewDPIRepository(osClient)
	dpiCircuitBreaker := dpiCB.NewCircuitBreaker(3, 30*time.Second)
	dpiCache := dpiCache.NewDPICache(2 * time.Minute)
	dpiSvc := dpiService.NewDPIService(dpiRepository, dpiCache, dpiCircuitBreaker)
	dpiH := dpiHandler.NewDPIHandler(dpiSvc)
	dpiH.RegisterRoutes(api)

	// Session Analysis
	sessionRepo := sessionRepo.NewSessionAnalysisRepository(osClient)
	sessionService := sessionService.NewSessionAnalysisService(sessionRepo)
	sessionHandler := sessionHandler.NewSessionAnalysisHandler(sessionService)
	sessionHandler.RegisterRoutes(api)

	anomalyRepository := anomalyRepo.NewAnomalyRepository(osClient)
	anomalyCache := anomalyCache.NewAnomalyCache(5 * time.Minute)
	anomalyCircuitBreaker := anomalyCB.NewCircuitBreaker(5, 30*time.Second)
	anomalyService := anomalyService.NewAnomalyService(anomalyRepository, anomalyCache, anomalyCircuitBreaker)
	anomalyHandler := anomalyHandler.NewAnomalyHandler(anomalyService)
	anomalyHandler.RegisterRoutes(api)

	// Records (Threat Hunting - OpenSearch query)
	recordsC := recordsCache.NewRecordsCache(redisClient, logger)
	recordsRepository := recordsRepo.NewRecordsRepositoryImpl(osClient)
	recordsSvc := recordsService.NewRecordsService(recordsRepository, recordsC, logger)
	recordsH := recordsHandler.NewRecordsHandler(recordsSvc, logger)
	recordsH.RegisterRoutes(api)

	// ── Detail Modules ──────────────────────────────────────────────────────────

	// Blocked IPs Detail (Suricata block events + blocklist)
	blockedIPsC := blockedIPsCache.NewBlockedIPsDetailCache(redisClient, logger)
	blockedIPsR := blockedIPsRepo.NewBlockedIPsDetailRepository(osClient)
	blockedIPsSvc := blockedIPsService.NewBlockedIPsDetailService(blockedIPsR, blockedIPsC, logger)
	blockedIPsH := blockedIPsHandler.NewBlockedIPsDetailHandler(blockedIPsSvc, logger)
	blockedIPsH.RegisterRoutes(api)

	// Critical Incidents Detail (SOC Incident Management — soc-incidents-*)
	criticalIncidentsC := criticalIncidentsCache.NewCriticalIncidentsDetailCache(redisClient, logger)
	criticalIncidentsR := criticalIncidentsRepo.NewCriticalIncidentsDetailRepository(osClient)
	criticalIncidentsSvc := criticalIncidentsService.NewCriticalIncidentsDetailService(criticalIncidentsR, criticalIncidentsC, logger)
	criticalIncidentsH := criticalIncidentsHandler.NewCriticalIncidentsDetailHandler(criticalIncidentsSvc, logger)
	criticalIncidentsH.RegisterRoutes(api)

	// Events Detail (All Events — Suricata + Zeek)
	eventsDetailC := eventsDetailCache.NewEventsDetailCache(redisClient, logger)
	eventsDetailR := eventsDetailRepo.NewEventsDetailRepository(osClient)
	eventsDetailSvc := eventsDetailService.NewEventsDetailService(eventsDetailR, eventsDetailC, logger)
	eventsDetailH := eventsDetailHandler.NewEventsDetailHandler(eventsDetailSvc, logger)
	eventsDetailH.RegisterRoutes(api)

	// MITRE ATT&CK — satu-satunya handler (mitre-attack lama sudah dihapus)
	// Registers: GET /api/mitre-attack        → matrix view (main page)
	//            GET /api/mitre-attack/alerts  → drill-down alerts per technique (detail page)
	//            GET /api/mitre-attack/health  → health check
	mitreDetailC := mitreDetailCache.NewMitreAttackCache(redisClient, logger)
	mitreDetailR := mitreDetailRepo.NewMitreAttackRepository(osClient)
	mitreDetailSvc := mitreDetailService.NewMitreAttackService(mitreDetailR, mitreDetailC, logger)
	mitreDetailH := mitreDetailHandler.NewMitreAttackHandler(mitreDetailSvc, logger)
	mitreDetailH.RegisterRoutes(api)

	// Response Time Detail (HTTP request logs dari Zeek http.log)
	responseTimeDetailC := responseTimeDetailCache.NewResponseTimeCache(redisClient, logger)
	responseTimeDetailR := responseTimeDetailRepo.NewResponseTimeRepository(osClient)
	responseTimeDetailSvc := responseTimeDetailService.NewResponseTimeService(responseTimeDetailR, responseTimeDetailC, logger)
	responseTimeDetailH := responseTimeDetailHandler.NewResponseTimeHandler(responseTimeDetailSvc, logger)
	responseTimeDetailH.RegisterRoutes(api)

	// Threats Detail (All Detections — Suricata alerts only)
	threatsDetailC := threatsDetailCache.NewThreatsDetailCache(redisClient, logger)
	threatsDetailR := threatsDetailRepo.NewThreatsDetailRepository(osClient)
	threatsDetailSvc := threatsDetailService.NewThreatsDetailService(threatsDetailR, threatsDetailC, logger)
	threatsDetailH := threatsDetailHandler.NewThreatsDetailHandler(threatsDetailSvc, logger)
	threatsDetailH.RegisterRoutes(api)

	throughputC := throughputCache.NewThroughputDetailCache(redisClient, logger)
	throughputR := throughputRepo.NewThroughputDetailRepository(osClient)
	throughputSvc := throughputService.NewThroughputDetailService(throughputR, throughputC, logger)
	throughputH := throughputHandler.NewThroughputDetailHandler(throughputSvc, logger)
	throughputH.RegisterRoutes(api)

	// Unique IPs Detail (Zeek conn aggregation — ndr-s1-engine1-*)
	uniqueIPsC := uniqueIPsCache.NewUniqueIPsDetailCache(redisClient, logger)
	uniqueIPsR := uniqueIPsRepo.NewUniqueIPsDetailRepository(osClient)
	uniqueIPsSvc := uniqueIPsService.NewUniqueIPsDetailService(uniqueIPsR, uniqueIPsC, logger)
	uniqueIPsH := uniqueIPsHandler.NewUniqueIPsDetailHandler(uniqueIPsSvc, logger)
	uniqueIPsH.RegisterRoutes(api)

	// Events/Hour Detail (Zeek + Suricata date_histogram per pipeline)
	eventsHourC := eventsHourCache.NewEventsHourDetailCache(redisClient, logger)
	eventsHourR := eventsHourRepo.NewEventsHourDetailRepository(osClient)
	eventsHourSvc := eventsHourService.NewEventsHourDetailService(eventsHourR, eventsHourC, logger)
	eventsHourH := eventsHourHandler.NewEventsHourDetailHandler(eventsHourSvc, logger)
	eventsHourH.RegisterRoutes(api)

	eventCorrC := eventCorrCache.NewEventCorrelationDetailCache(redisClient, logger)
	eventCorrR := eventCorrRepo.NewEventCorrelationDetailRepository(osClient)
	eventCorrSvc := eventCorrService.NewEventCorrelationDetailService(eventCorrR, eventCorrC, logger)
	eventCorrH := eventCorrHandler.NewEventCorrelationDetailHandler(eventCorrSvc, logger)
	eventCorrH.RegisterRoutes(api)

	// 4. Start Server
	logger.Info("Starting server", zap.String("port", cfg.Port))
	e.Logger.Fatal(e.Start(":" + cfg.Port))
}

func rateLimiter(r rate.Limit, b int) echo.MiddlewareFunc {
	limiter := rate.NewLimiter(r, b)
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !limiter.Allow() {
				return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "rate limit exceeded"})
			}
			return next(c)
		}
	}
}