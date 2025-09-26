# 撲克遊戲專案測試 Makefile
# 版本: 1.0.0
# 更新日期: 2025-01-25

.PHONY: help test test-unit test-integration test-e2e test-coverage test-performance
.PHONY: build-test setup-test-env cleanup-test-env start-services stop-services
.PHONY: test-go test-unity test-all lint format check-deps docker-test
.PHONY: load-test security-test generate-mocks validate-test-data

# 默認目標
.DEFAULT_GOAL := help

# 配置變數
TEST_TIMEOUT := 30m
COVERAGE_THRESHOLD := 80
PARALLEL_JOBS := 4
TEST_ENV := test

# 顏色定義
RED := \033[31m
GREEN := \033[32m
YELLOW := \033[33m
BLUE := \033[34m
RESET := \033[0m

# =================
# 幫助和資訊
# =================

help: ## 顯示幫助資訊
	@echo "$(GREEN)撲克遊戲測試管理工具$(RESET)"
	@echo ""
	@echo "$(BLUE)可用指令:$(RESET)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(YELLOW)%-20s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""
	@echo "$(BLUE)測試類型:$(RESET)"
	@echo "  $(YELLOW)test-unit$(RESET)        執行單元測試"
	@echo "  $(YELLOW)test-integration$(RESET) 執行整合測試"
	@echo "  $(YELLOW)test-e2e$(RESET)         執行端到端測試"
	@echo "  $(YELLOW)test-all$(RESET)         執行全部測試"
	@echo ""
	@echo "$(BLUE)測試環境:$(RESET)"
	@echo "  $(YELLOW)setup-test-env$(RESET)   設置測試環境"
	@echo "  $(YELLOW)start-services$(RESET)   啟動測試服務"
	@echo "  $(YELLOW)stop-services$(RESET)    停止測試服務"
	@echo ""

version: ## 顯示版本資訊
	@echo "$(GREEN)撲克遊戲測試套件 v1.0.0$(RESET)"
	@echo "Go版本: $(shell go version 2>/dev/null || echo '未安裝')"
	@echo "Docker版本: $(shell docker --version 2>/dev/null || echo '未安裝')"
	@echo "Unity版本: 2022.3.55f1"

# =================
# 依賴檢查
# =================

check-deps: ## 檢查所需依賴
	@echo "$(BLUE)檢查測試依賴...$(RESET)"
	@command -v go >/dev/null 2>&1 || { echo "$(RED)錯誤: Go 未安裝$(RESET)"; exit 1; }
	@command -v docker >/dev/null 2>&1 || { echo "$(RED)錯誤: Docker 未安裝$(RESET)"; exit 1; }
	@command -v docker-compose >/dev/null 2>&1 || { echo "$(RED)錯誤: Docker Compose 未安裝$(RESET)"; exit 1; }
	@echo "$(GREEN)✓ 所有依賴檢查通過$(RESET)"

install-tools: ## 安裝測試工具
	@echo "$(BLUE)安裝Go測試工具...$(RESET)"
	go install github.com/golang/mock/mockgen@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/vektra/mockery/v2@latest
	go install golang.org/x/tools/cmd/cover@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest
	@echo "$(GREEN)✓ 測試工具安裝完成$(RESET)"

# =================
# 環境管理
# =================

setup-test-env: check-deps ## 設置完整測試環境
	@echo "$(BLUE)設置測試環境...$(RESET)"
	@chmod +x scripts/setup-test-environment.sh
	@./scripts/setup-test-environment.sh
	@echo "$(GREEN)✓ 測試環境設置完成$(RESET)"

start-services: ## 啟動測試服務
	@echo "$(BLUE)啟動測試服務...$(RESET)"
	docker-compose -f docker-compose.test.yml up -d postgres-test redis-test
	@echo "$(YELLOW)等待服務就緒...$(RESET)"
	@sleep 10
	@./scripts/wait-for-services.sh
	@echo "$(GREEN)✓ 測試服務已啟動$(RESET)"

stop-services: ## 停止測試服務
	@echo "$(BLUE)停止測試服務...$(RESET)"
	docker-compose -f docker-compose.test.yml down
	@echo "$(GREEN)✓ 測試服務已停止$(RESET)"

cleanup-test-env: ## 清理測試環境
	@echo "$(BLUE)清理測試環境...$(RESET)"
	docker-compose -f docker-compose.test.yml down -v
	docker system prune -f --filter label=test=true
	rm -rf ./test-results/*
	@echo "$(GREEN)✓ 測試環境清理完成$(RESET)"

# =================
# 代碼質量
# =================

lint: ## 執行代碼檢查
	@echo "$(BLUE)執行Go代碼檢查...$(RESET)"
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && golangci-lint run ./... || true; \
	else \
		echo "$(YELLOW)警告: poker-backend目錄不存在$(RESET)"; \
	fi

format: ## 格式化代碼
	@echo "$(BLUE)格式化Go代碼...$(RESET)"
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && go fmt ./...; \
		cd poker-backend && go mod tidy; \
	fi
	@echo "$(GREEN)✓ 代碼格式化完成$(RESET)"

generate-mocks: ## 生成Mock文件
	@echo "$(BLUE)生成Mock文件...$(RESET)"
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && go generate ./...; \
	fi
	@echo "$(GREEN)✓ Mock文件生成完成$(RESET)"

# =================
# 單元測試
# =================

test-unit: ## 執行單元測試
	@echo "$(BLUE)執行單元測試...$(RESET)"
	@mkdir -p test-results/unit
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go test -v -race -timeout $(TEST_TIMEOUT) \
			-coverprofile=../test-results/unit/coverage.out \
			-covermode=atomic \
			./internal/... ./pkg/... \
			2>&1 | tee ../test-results/unit/unit-test.log; \
	fi
	@echo "$(GREEN)✓ 單元測試完成$(RESET)"

test-unit-legacy: ## 執行舊版C#單元測試
	@echo "$(BLUE)執行舊版C#單元測試...$(RESET)"
	@mkdir -p test-results/legacy
	@if [ -d "mainServer/pGrServer" ]; then \
		cd mainServer/pGrServer && \
		dotnet test TestProjectWinner/TestProjectWinner.csproj \
			--logger "trx;LogFileName=../../test-results/legacy/legacy-tests.trx" \
			--logger "console;verbosity=detailed" \
			2>&1 | tee ../../test-results/legacy/legacy-test.log; \
	fi
	@echo "$(GREEN)✓ 舊版測試完成$(RESET)"

# =================
# 整合測試
# =================

test-integration: start-services ## 執行整合測試
	@echo "$(BLUE)執行整合測試...$(RESET)"
	@mkdir -p test-results/integration
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go test -v -tags=integration -timeout $(TEST_TIMEOUT) \
			-coverprofile=../test-results/integration/coverage.out \
			./tests/integration/... \
			2>&1 | tee ../test-results/integration/integration-test.log; \
	fi
	@echo "$(GREEN)✓ 整合測試完成$(RESET)"

# =================
# Unity測試
# =================

test-unity: ## 執行Unity測試
	@echo "$(BLUE)執行Unity測試...$(RESET)"
	@mkdir -p test-results/unity
	@if [ -d "UnityProject/PokerGame" ]; then \
		echo "Unity測試需要Unity編輯器環境，請手動執行或使用CI/CD"; \
		echo "手動執行指令:"; \
		echo "unity -batchmode -quit -projectPath ./UnityProject/PokerGame"; \
		echo "  -runTests -testPlatform editmode"; \
		echo "  -testResults ./test-results/unity/editmode-results.xml"; \
	fi

# =================
# 端到端測試
# =================

test-e2e: start-services ## 執行端到端測試
	@echo "$(BLUE)執行端到端測試...$(RESET)"
	@mkdir -p test-results/e2e
	@echo "$(BLUE)啟動完整測試環境...$(RESET)"
	docker-compose -f docker-compose.test.yml up -d
	@./scripts/wait-for-services.sh
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go test -v -tags=e2e -timeout $(TEST_TIMEOUT) \
			./tests/e2e/... \
			2>&1 | tee ../test-results/e2e/e2e-test.log; \
	fi
	@echo "$(GREEN)✓ 端到端測試完成$(RESET)"

# =================
# 性能和負載測試
# =================

test-performance: start-services ## 執行性能測試
	@echo "$(BLUE)執行性能測試...$(RESET)"
	@mkdir -p test-results/performance
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go test -v -tags=performance -timeout $(TEST_TIMEOUT) \
			-benchmem -bench=. \
			./tests/performance/... \
			2>&1 | tee ../test-results/performance/performance-test.log; \
	fi
	@echo "$(GREEN)✓ 性能測試完成$(RESET)"

load-test: ## 執行負載測試
	@echo "$(BLUE)執行負載測試...$(RESET)"
	@mkdir -p test-results/load
	docker-compose -f docker-compose.test.yml --profile load-testing up -d
	@echo "$(YELLOW)負載測試運行中，請等待...$(RESET)"
	docker-compose -f docker-compose.test.yml logs -f load-test
	@echo "$(GREEN)✓ 負載測試完成$(RESET)"

# =================
# 安全性測試
# =================

security-test: ## 執行安全性測試
	@echo "$(BLUE)執行安全性測試...$(RESET)"
	@mkdir -p test-results/security
	@if [ -d "poker-backend" ]; then \
		echo "執行漏洞掃描..."; \
		cd poker-backend && govulncheck ./... > ../test-results/security/vuln-scan.log 2>&1 || true; \
		echo "執行靜態安全分析..."; \
		cd poker-backend && gosec ./... > ../test-results/security/static-analysis.log 2>&1 || true; \
	fi
	@echo "$(GREEN)✓ 安全性測試完成$(RESET)"

# =================
# 測試覆蓋率
# =================

test-coverage: ## 生成測試覆蓋率報告
	@echo "$(BLUE)生成測試覆蓋率報告...$(RESET)"
	@mkdir -p test-results/coverage
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go test -coverprofile=../test-results/coverage/coverage.out -coverpkg=./... ./... && \
		go tool cover -html=../test-results/coverage/coverage.out -o ../test-results/coverage/coverage.html && \
		go tool cover -func=../test-results/coverage/coverage.out > ../test-results/coverage/coverage-summary.txt; \
		echo "$(YELLOW)覆蓋率報告: test-results/coverage/coverage.html$(RESET)"; \
	fi

check-coverage: test-coverage ## 檢查測試覆蓋率是否達標
	@echo "$(BLUE)檢查測試覆蓋率...$(RESET)"
	@if [ -f "test-results/coverage/coverage-summary.txt" ]; then \
		coverage=$$(tail -1 test-results/coverage/coverage-summary.txt | grep -oE '[0-9]+\.[0-9]+%' | head -1 | sed 's/%//'); \
		if [ $$(echo "$$coverage >= $(COVERAGE_THRESHOLD)" | bc -l) -eq 1 ]; then \
			echo "$(GREEN)✓ 覆蓋率 $$coverage% >= $(COVERAGE_THRESHOLD)%$(RESET)"; \
		else \
			echo "$(RED)✗ 覆蓋率 $$coverage% < $(COVERAGE_THRESHOLD)%$(RESET)"; \
			exit 1; \
		fi \
	else \
		echo "$(YELLOW)警告: 覆蓋率文件不存在$(RESET)"; \
	fi

# =================
# 組合測試指令
# =================

test: test-unit test-integration ## 執行基本測試套件
	@echo "$(GREEN)✓ 基本測試套件完成$(RESET)"

test-all: check-deps generate-mocks test-unit test-integration test-e2e test-coverage ## 執行全部測試
	@echo "$(GREEN)✓ 全部測試完成$(RESET)"
	@echo "$(BLUE)測試結果摘要:$(RESET)"
	@find test-results -name "*.log" -exec echo "  {}" \;

test-ci: ## CI/CD專用測試流程
	@echo "$(BLUE)執行CI/CD測試流程...$(RESET)"
	$(MAKE) check-deps
	$(MAKE) format
	$(MAKE) lint
	$(MAKE) generate-mocks
	$(MAKE) test-unit
	$(MAKE) test-integration
	$(MAKE) check-coverage
	@echo "$(GREEN)✓ CI/CD測試流程完成$(RESET)"

# =================
# Docker測試
# =================

docker-test: ## 在Docker容器中執行測試
	@echo "$(BLUE)在Docker容器中執行測試...$(RESET)"
	docker-compose -f docker-compose.test.yml run --rm test-orchestrator
	@echo "$(GREEN)✓ Docker測試完成$(RESET)"

docker-build-test: ## 建置測試Docker映像
	@echo "$(BLUE)建置測試Docker映像...$(RESET)"
	@if [ -d "poker-backend" ]; then \
		docker build -f poker-backend/cmd/auth/Dockerfile.test -t poker-auth-test ./poker-backend; \
		docker build -f poker-backend/cmd/game/Dockerfile.test -t poker-game-test ./poker-backend; \
		docker build -f poker-backend/cmd/user/Dockerfile.test -t poker-user-test ./poker-backend; \
	fi
	@echo "$(GREEN)✓ 測試映像建置完成$(RESET)"

# =================
# 測試資料管理
# =================

init-test-data: start-services ## 初始化測試資料
	@echo "$(BLUE)初始化測試資料...$(RESET)"
	@if [ -f "scripts/init-test-data.sh" ]; then \
		./scripts/init-test-data.sh; \
	else \
		echo "$(YELLOW)警告: 測試資料初始化腳本不存在$(RESET)"; \
	fi
	@echo "$(GREEN)✓ 測試資料初始化完成$(RESET)"

validate-test-data: ## 驗證測試資料完整性
	@echo "$(BLUE)驗證測試資料完整性...$(RESET)"
	@mkdir -p test-results/validation
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go run ./scripts/validate-test-data/main.go \
			--db-host=localhost --db-port=5433 \
			--db-name=poker_test --db-user=testuser --db-password=testpass \
			> ../test-results/validation/data-validation.log 2>&1; \
	fi
	@echo "$(GREEN)✓ 測試資料驗證完成$(RESET)"

cleanup-test-data: ## 清理測試資料
	@echo "$(BLUE)清理測試資料...$(RESET)"
	@if [ -f "scripts/cleanup-test-data.sh" ]; then \
		./scripts/cleanup-test-data.sh; \
	fi
	@echo "$(GREEN)✓ 測試資料清理完成$(RESET)"

# =================
# 報告生成
# =================

generate-report: ## 生成綜合測試報告
	@echo "$(BLUE)生成綜合測試報告...$(RESET)"
	@mkdir -p test-results/reports
	@if [ -f "scripts/generate-report.sh" ]; then \
		./scripts/generate-report.sh; \
	else \
		echo "$(YELLOW)手動生成報告: 檢查 test-results/ 目錄$(RESET)"; \
		find test-results -name "*.log" -o -name "*.xml" -o -name "*.html" | head -10; \
	fi
	@echo "$(GREEN)✓ 測試報告生成完成$(RESET)"

open-coverage: ## 打開覆蓋率報告
	@if [ -f "test-results/coverage/coverage.html" ]; then \
		open test-results/coverage/coverage.html 2>/dev/null || \
		xdg-open test-results/coverage/coverage.html 2>/dev/null || \
		echo "請手動打開: test-results/coverage/coverage.html"; \
	else \
		echo "$(RED)錯誤: 覆蓋率報告不存在，請先執行 make test-coverage$(RESET)"; \
	fi

# =================
# 工具和維護
# =================

watch-tests: ## 監控文件變化並自動執行測試
	@echo "$(BLUE)開始監控測試...$(RESET)"
	@if command -v fswatch >/dev/null 2>&1; then \
		fswatch -o ./poker-backend --exclude=".*\.log$$" | xargs -n1 -I{} make test-unit; \
	elif command -v inotifywait >/dev/null 2>&1; then \
		while inotifywait -e modify -r ./poker-backend; do make test-unit; done; \
	else \
		echo "$(RED)錯誤: 需要安裝 fswatch 或 inotify-tools$(RESET)"; \
	fi

benchmark: ## 執行基準測試
	@echo "$(BLUE)執行基準測試...$(RESET)"
	@mkdir -p test-results/benchmark
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go test -bench=. -benchmem -count=3 \
			./internal/... ./pkg/... \
			> ../test-results/benchmark/benchmark.log 2>&1; \
	fi
	@echo "$(GREEN)✓ 基準測試完成$(RESET)"

profile: ## 執行性能分析
	@echo "$(BLUE)執行性能分析...$(RESET)"
	@mkdir -p test-results/profile
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && \
		go test -cpuprofile=../test-results/profile/cpu.prof \
			-memprofile=../test-results/profile/mem.prof \
			-bench=. ./tests/performance/...; \
	fi
	@echo "$(GREEN)✓ 性能分析完成$(RESET)"

# =================
# 清理操作
# =================

clean: ## 清理測試產生的文件
	@echo "$(BLUE)清理測試文件...$(RESET)"
	rm -rf test-results/*
	@if [ -d "poker-backend" ]; then \
		cd poker-backend && go clean -testcache -cache; \
	fi
	@echo "$(GREEN)✓ 清理完成$(RESET)"

clean-all: clean cleanup-test-env ## 完全清理測試環境
	@echo "$(GREEN)✓ 完全清理完成$(RESET)"

# =================
# 狀態檢查
# =================

status: ## 顯示測試環境狀態
	@echo "$(BLUE)測試環境狀態:$(RESET)"
	@echo ""
	@echo "$(YELLOW)Docker服務:$(RESET)"
	@docker-compose -f docker-compose.test.yml ps 2>/dev/null || echo "  未啟動"
	@echo ""
	@echo "$(YELLOW)最近測試結果:$(RESET)"
	@if [ -d "test-results" ]; then \
		find test-results -name "*.log" -newer test-results -exec echo "  {}" \; 2>/dev/null | head -5; \
	else \
		echo "  無測試結果"; \
	fi
	@echo ""

logs: ## 顯示測試服務日志
	@echo "$(BLUE)顯示測試服務日志...$(RESET)"
	docker-compose -f docker-compose.test.yml logs --tail=50

# 確保所有腳本可執行
$(shell chmod +x scripts/*.sh 2>/dev/null || true)