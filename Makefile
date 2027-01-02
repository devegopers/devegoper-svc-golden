test:
	DATABASE_DSN=mongodb://devegopers_svc_golden:devegopers_svc_golden@192.168.1.100:30017/devegopers_svc_golden?authSource=devegopers_svc_golden \
	DATABASE_NAME=devegopers_svc_golden \
	DATABASE_COLLECTION=faqs \
	go test -v --count=1 ./...

proto:
	protoc \
	-I internal/infrastructure/proto \
	--go_out=internal/infrastructure/grpc \
	--go_opt=paths=source_relative \
	--go-grpc_out=internal/infrastructure/grpc \
	--go-grpc_opt=paths=source_relative \
	internal/infrastructure/proto/model.proto

start-http:
	DATABASE_DSN=mongodb://devegopers_svc_golden:devegopers_svc_golden@192.168.1.100:30017/devegopers_svc_golden?authSource=devegopers_svc_golden \
	DATABASE_NAME=devegopers_svc_golden \
	DATABASE_COLLECTION=faqs \
	SERVER_ADDRESS=:3000 \
	OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4317 \
	go run cmd/http/main.go

start-grpc:
	DATABASE_DSN=mongodb://devegopers_svc_golden:devegopers_svc_golden@192.168.1.100:30017/devegopers_svc_golden?authSource=devegopers_svc_golden \
	DATABASE_NAME=devegopers_svc_golden \
	DATABASE_COLLECTION=faqs \
	SERVER_ADDRESS=:3000  \
	OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4317 \
	go run cmd/grpc/main.go

local-forward-collector:
	kubectl -n observability port-forward svc/otel-collector 4317:4317
local-forward-loki:
	kubectl -n observability port-forward svc/loki 3100:3100
local-logs-collector:
	kubectl -n observability logs -l app=otel-collector -f
local-forward-grafana:
	kubectl -n observability port-forward svc/grafana 3001:3000
local-forward-prometheus:
	kubectl -n observability port-forward svc/prometheus 9090:9090

support-git-hooks:
	cp etc/pre-commit .git/hooks/pre-commit && chmod u+x .git/hooks/pre-commit

tools-clone:
	@if [ -z "$(SERVICE_NAME)" ] || [ -z "$(MODEL_SINGULAR)" ] || [ -z "$(MODEL_PLURAL)" ]; then \
		echo "Error: faltan parámetros obligatorios." >&2; \
		echo "Uso: make clone SERVICE_NAME=<nombre> MODEL_SINGULAR=<singular> MODEL_PLURAL=<plural>" >&2; \
		exit 1; \
	fi
	go run cmd/tools/clone.go "$(SERVICE_NAME)" "$(MODEL_SINGULAR)" "$(MODEL_PLURAL)" 