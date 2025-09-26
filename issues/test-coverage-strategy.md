# 測試覆蓋率達成策略

## 覆蓋率目標與標準

### 整體目標
- **總體覆蓋率**: 80%+
- **核心業務邏輯**: 95%+
- **API層**: 90%+
- **資料訪問層**: 85%+
- **工具和輔助功能**: 70%+

### 分模組覆蓋率要求

| 模組類型 | 最低要求 | 目標 | 優先級 |
|---------|---------|------|--------|
| **撲克遊戲邏輯** | 95% | 98% | P0 |
| **用戶認證授權** | 90% | 95% | P0 |
| **金錢/籌碼管理** | 95% | 98% | P0 |
| **多人遊戲協調** | 85% | 90% | P1 |
| **網路通信** | 80% | 85% | P1 |
| **資料庫操作** | 85% | 90% | P1 |
| **快取機制** | 75% | 80% | P2 |
| **日誌監控** | 60% | 70% | P2 |
| **配置管理** | 70% | 75% | P2 |

## 實施策略

### 階段一：基線建立 (Week 1-2)

#### 1. 現有代碼覆蓋率分析
```bash
# Go 後端覆蓋率檢查
cd poker-backend
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# 生成模組級別報告
go tool cover -func=coverage.out | sort -k3 -nr > module-coverage.txt
```

#### 2. 覆蓋率基線測量工具
```go
// scripts/coverage-analyzer/main.go
package main

import (
    "bufio"
    "fmt"
    "os"
    "regexp"
    "strconv"
    "strings"
)

type ModuleCoverage struct {
    Module   string
    Coverage float64
    Lines    int
    Priority string
}

func analyzeModuleCoverage(coverageFile string) ([]ModuleCoverage, error) {
    file, err := os.Open(coverageFile)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var modules []ModuleCoverage
    scanner := bufio.NewScanner(file)

    // 正則表達式匹配覆蓋率行
    re := regexp.MustCompile(`^(.+)\s+(\d+\.\d+)%$`)

    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if matches := re.FindStringSubmatch(line); matches != nil {
            coverage, _ := strconv.ParseFloat(matches[2], 64)

            module := ModuleCoverage{
                Module:   matches[1],
                Coverage: coverage,
                Priority: classifyPriority(matches[1]),
            }

            modules = append(modules, module)
        }
    }

    return modules, scanner.Err()
}

func classifyPriority(module string) string {
    highPriorityPatterns := []string{"game", "poker", "auth", "user", "token"}
    mediumPriorityPatterns := []string{"network", "database", "cache"}

    module = strings.ToLower(module)

    for _, pattern := range highPriorityPatterns {
        if strings.Contains(module, pattern) {
            return "P0"
        }
    }

    for _, pattern := range mediumPriorityPatterns {
        if strings.Contains(module, pattern) {
            return "P1"
        }
    }

    return "P2"
}

func generateCoverageReport(modules []ModuleCoverage) {
    fmt.Println("# 測試覆蓋率分析報告")
    fmt.Println()

    totalCoverage := 0.0
    p0Modules := 0
    p0Coverage := 0.0

    fmt.Printf("| %-40s | %-10s | %-8s | %-8s |\n", "模組", "覆蓋率", "優先級", "狀態")
    fmt.Printf("| %-40s | %-10s | %-8s | %-8s |\n",
        strings.Repeat("-", 40),
        strings.Repeat("-", 10),
        strings.Repeat("-", 8),
        strings.Repeat("-", 8))

    for _, module := range modules {
        status := "✓"
        threshold := getThresholdForPriority(module.Priority)

        if module.Coverage < threshold {
            status = "✗"
        }

        fmt.Printf("| %-40s | %8.1f%% | %-8s | %-8s |\n",
            module.Module, module.Coverage, module.Priority, status)

        totalCoverage += module.Coverage

        if module.Priority == "P0" {
            p0Modules++
            p0Coverage += module.Coverage
        }
    }

    fmt.Println()
    fmt.Printf("總體覆蓋率: %.1f%%\n", totalCoverage/float64(len(modules)))
    if p0Modules > 0 {
        fmt.Printf("P0模組平均覆蓋率: %.1f%%\n", p0Coverage/float64(p0Modules))
    }
}

func getThresholdForPriority(priority string) float64 {
    switch priority {
    case "P0":
        return 95.0
    case "P1":
        return 85.0
    case "P2":
        return 70.0
    default:
        return 60.0
    }
}
```

#### 3. 覆蓋率監控 Makefile 目標
```makefile
# 添加到主 Makefile

check-coverage-detailed: test-coverage ## 詳細覆蓋率分析
	@echo "$(BLUE)執行詳細覆蓋率分析...$(RESET)"
	@go run ./scripts/coverage-analyzer/main.go \
		-coverage-file=test-results/coverage/coverage-summary.txt \
		-output=test-results/coverage/detailed-report.md
	@echo "$(GREEN)詳細覆蓋率報告已生成$(RESET)"

coverage-diff: ## 比較覆蓋率變化
	@echo "$(BLUE)比較覆蓋率變化...$(RESET)"
	@if [ -f "test-results/coverage/previous-coverage.txt" ]; then \
		./scripts/compare-coverage.sh \
			test-results/coverage/previous-coverage.txt \
			test-results/coverage/coverage-summary.txt; \
	else \
		echo "$(YELLOW)沒有之前的覆蓋率資料進行比較$(RESET)"; \
		cp test-results/coverage/coverage-summary.txt \
		   test-results/coverage/previous-coverage.txt; \
	fi

enforce-coverage: check-coverage ## 強制執行覆蓋率要求
	@echo "$(BLUE)檢查覆蓋率是否符合要求...$(RESET)"
	@go run ./scripts/enforce-coverage/main.go \
		-coverage-file=test-results/coverage/coverage-summary.txt \
		-config=coverage-requirements.json
```

### 階段二：高優先級模組完善 (Week 3-4)

#### 1. 撲克遊戲邏輯測試增強

**核心類別測試覆蓋**
```go
// internal/game/poker/hand_evaluator_test.go
package poker

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/suite"
)

type HandEvaluatorTestSuite struct {
    suite.Suite
    evaluator *HandEvaluator
}

func (suite *HandEvaluatorTestSuite) SetupTest() {
    suite.evaluator = NewHandEvaluator()
}

// 測試所有牌型
func (suite *HandEvaluatorTestSuite) TestAllHandTypes() {
    testCases := []struct {
        name     string
        cards    []Card
        expected HandType
        rank     int
    }{
        {
            name: "Royal Flush - Hearts",
            cards: []Card{
                {Suit: Hearts, Value: Ace},
                {Suit: Hearts, Value: King},
                {Suit: Hearts, Value: Queen},
                {Suit: Hearts, Value: Jack},
                {Suit: Hearts, Value: Ten},
            },
            expected: RoyalFlush,
            rank:     1,
        },
        {
            name: "Straight Flush - Spades 9 High",
            cards: []Card{
                {Suit: Spades, Value: Nine},
                {Suit: Spades, Value: Eight},
                {Suit: Spades, Value: Seven},
                {Suit: Spades, Value: Six},
                {Suit: Spades, Value: Five},
            },
            expected: StraightFlush,
            rank:     9,
        },
        {
            name: "Four of a Kind - Aces",
            cards: []Card{
                {Suit: Hearts, Value: Ace},
                {Suit: Spades, Value: Ace},
                {Suit: Clubs, Value: Ace},
                {Suit: Diamonds, Value: Ace},
                {Suit: Hearts, Value: King},
            },
            expected: FourOfAKind,
            rank:     14,
        },
        // 添加所有牌型的測試用例...
    }

    for _, tc := range testCases {
        suite.Run(tc.name, func() {
            result := suite.evaluator.EvaluateHand(tc.cards)
            suite.Equal(tc.expected, result.Type)
            suite.Equal(tc.rank, result.Rank)
        })
    }
}

// 測試邊界條件
func (suite *HandEvaluatorTestSuite) TestEdgeCases() {
    // 空手牌
    suite.Run("Empty Hand", func() {
        result := suite.evaluator.EvaluateHand([]Card{})
        suite.Equal(HighCard, result.Type)
    })

    // 少於5張牌
    suite.Run("Less Than 5 Cards", func() {
        cards := []Card{
            {Suit: Hearts, Value: Ace},
            {Suit: Spades, Value: King},
        }
        result := suite.evaluator.EvaluateHand(cards)
        suite.Equal(HighCard, result.Type)
    })

    // Ace低順子 (A-2-3-4-5)
    suite.Run("Ace Low Straight", func() {
        cards := []Card{
            {Suit: Hearts, Value: Ace},
            {Suit: Spades, Value: Two},
            {Suit: Clubs, Value: Three},
            {Suit: Diamonds, Value: Four},
            {Suit: Hearts, Value: Five},
        }
        result := suite.evaluator.EvaluateHand(cards)
        suite.Equal(Straight, result.Type)
        suite.Equal(5, result.Rank) // 5高順子
    })
}

// 測試牌型比較
func (suite *HandEvaluatorTestSuite) TestHandComparison() {
    // 同牌型不同rank的比較
    acesPair := suite.evaluator.EvaluateHand([]Card{
        {Suit: Hearts, Value: Ace},
        {Suit: Spades, Value: Ace},
        {Suit: Clubs, Value: King},
        {Suit: Diamonds, Value: Queen},
        {Suit: Hearts, Value: Jack},
    })

    kingsPair := suite.evaluator.EvaluateHand([]Card{
        {Suit: Hearts, Value: King},
        {Suit: Spades, Value: King},
        {Suit: Clubs, Value: Ace},
        {Suit: Diamonds, Value: Queen},
        {Suit: Hearts, Value: Jack},
    })

    suite.Greater(acesPair.Rank, kingsPair.Rank)
}

func TestHandEvaluatorTestSuite(t *testing.T) {
    suite.Run(t, new(HandEvaluatorTestSuite))
}
```

#### 2. 用戶認證模組測試
```go
// internal/auth/service_test.go
package auth

import (
    "context"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/golang-jwt/jwt/v4"
)

type MockUserRepository struct {
    mock.Mock
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
    args := m.Called(ctx, username)
    return args.Get(0).(*User), args.Error(1)
}

func (m *MockUserRepository) Create(ctx context.Context, user *User) error {
    args := m.Called(ctx, user)
    return args.Error(0)
}

type MockPasswordHasher struct {
    mock.Mock
}

func (m *MockPasswordHasher) Hash(password string) (string, error) {
    args := m.Called(password)
    return args.String(0), args.Error(1)
}

func (m *MockPasswordHasher) Verify(password, hash string) bool {
    args := m.Called(password, hash)
    return args.Bool(0)
}

func TestAuthService_Login_Success(t *testing.T) {
    // Arrange
    mockUserRepo := new(MockUserRepository)
    mockHasher := new(MockPasswordHasher)

    service := NewAuthService(mockUserRepo, mockHasher, "test-secret", time.Hour)

    user := &User{
        ID:           "user123",
        Username:     "testuser",
        Email:        "test@example.com",
        PasswordHash: "hashed_password",
        Tokens:       1000,
        IsActive:     true,
    }

    ctx := context.Background()

    mockUserRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)
    mockHasher.On("Verify", "password123", "hashed_password").Return(true)

    // Act
    result, err := service.Login(ctx, &LoginRequest{
        Username: "testuser",
        Password: "password123",
    })

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.NotEmpty(t, result.Token)
    assert.Equal(t, user.ID, result.User.ID)

    // 驗證JWT token
    token, err := jwt.Parse(result.Token, func(token *jwt.Token) (interface{}, error) {
        return []byte("test-secret"), nil
    })
    assert.NoError(t, err)
    assert.True(t, token.Valid)

    mockUserRepo.AssertExpectations(t)
    mockHasher.AssertExpectations(t)
}

func TestAuthService_Login_InvalidPassword(t *testing.T) {
    mockUserRepo := new(MockUserRepository)
    mockHasher := new(MockPasswordHasher)

    service := NewAuthService(mockUserRepo, mockHasher, "test-secret", time.Hour)

    user := &User{
        Username:     "testuser",
        PasswordHash: "hashed_password",
        IsActive:     true,
    }

    ctx := context.Background()

    mockUserRepo.On("GetByUsername", ctx, "testuser").Return(user, nil)
    mockHasher.On("Verify", "wrong_password", "hashed_password").Return(false)

    result, err := service.Login(ctx, &LoginRequest{
        Username: "testuser",
        Password: "wrong_password",
    })

    assert.Error(t, err)
    assert.Nil(t, result)
    assert.Equal(t, ErrInvalidCredentials, err)
}

func TestAuthService_Register_Success(t *testing.T) {
    mockUserRepo := new(MockUserRepository)
    mockHasher := new(MockPasswordHasher)

    service := NewAuthService(mockUserRepo, mockHasher, "test-secret", time.Hour)

    ctx := context.Background()
    hashedPassword := "hashed_password123"

    mockUserRepo.On("GetByUsername", ctx, "newuser").Return((*User)(nil), ErrUserNotFound)
    mockHasher.On("Hash", "password123").Return(hashedPassword, nil)
    mockUserRepo.On("Create", ctx, mock.AnythingOfType("*auth.User")).Return(nil)

    result, err := service.Register(ctx, &RegisterRequest{
        Username: "newuser",
        Email:    "newuser@example.com",
        Password: "password123",
    })

    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, "newuser", result.User.Username)

    mockUserRepo.AssertExpectations(t)
    mockHasher.AssertExpectations(t)
}

// 測試JWT令牌驗證
func TestAuthService_ValidateToken(t *testing.T) {
    service := NewAuthService(nil, nil, "test-secret", time.Hour)

    // 創建有效令牌
    claims := &TokenClaims{
        UserID:   "user123",
        Username: "testuser",
        StandardClaims: jwt.StandardClaims{
            ExpiresAt: time.Now().Add(time.Hour).Unix(),
            IssuedAt:  time.Now().Unix(),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString([]byte("test-secret"))
    assert.NoError(t, err)

    // 驗證令牌
    parsedClaims, err := service.ValidateToken(tokenString)
    assert.NoError(t, err)
    assert.Equal(t, "user123", parsedClaims.UserID)
    assert.Equal(t, "testuser", parsedClaims.Username)
}

func TestAuthService_ValidateToken_Expired(t *testing.T) {
    service := NewAuthService(nil, nil, "test-secret", time.Hour)

    // 創建過期令牌
    claims := &TokenClaims{
        UserID:   "user123",
        Username: "testuser",
        StandardClaims: jwt.StandardClaims{
            ExpiresAt: time.Now().Add(-time.Hour).Unix(), // 1小時前過期
            IssuedAt:  time.Now().Add(-2 * time.Hour).Unix(),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString([]byte("test-secret"))
    assert.NoError(t, err)

    // 驗證過期令牌應該失敗
    parsedClaims, err := service.ValidateToken(tokenString)
    assert.Error(t, err)
    assert.Nil(t, parsedClaims)
}
```

### 階段三：整合測試覆蓋 (Week 5-6)

#### 1. API端點測試
```go
// tests/integration/api_test.go
package integration

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "testing"

    "github.com/gavv/httpexpect/v2"
    "github.com/stretchr/testify/suite"
)

type APITestSuite struct {
    suite.Suite
    server   *http.Server
    baseURL  string
    httpExpect *httpexpect.Expect
}

func (suite *APITestSuite) SetupSuite() {
    // 設置測試伺服器
    suite.baseURL = "http://localhost:9002"
    suite.httpExpect = httpexpect.New(suite.T(), suite.baseURL)
}

func (suite *APITestSuite) TestUserRegistrationFlow() {
    // 1. 註冊新用戶
    registerResp := suite.httpExpect.POST("/auth/register").
        WithJSON(map[string]interface{}{
            "username": "testuser_" + suite.generateRandomString(8),
            "email":    "test@example.com",
            "password": "password123",
        }).
        Expect().
        Status(http.StatusCreated).
        JSON()

    registerResp.Object().ContainsKey("token")
    registerResp.Object().ContainsKey("user")

    token := registerResp.Object().Value("token").String().Raw()

    // 2. 使用令牌獲取用戶資訊
    suite.httpExpect.GET("/user/profile").
        WithHeader("Authorization", "Bearer "+token).
        Expect().
        Status(http.StatusOK).
        JSON().
        Object().
        ContainsKey("username")
}

func (suite *APITestSuite) TestGameTableOperations() {
    // 先註冊用戶並獲取令牌
    token := suite.createTestUserAndGetToken()

    // 1. 創建遊戲桌
    createTableResp := suite.httpExpect.POST("/game/tables").
        WithHeader("Authorization", "Bearer "+token).
        WithJSON(map[string]interface{}{
            "name":        "Test Table",
            "max_players": 6,
            "min_tokens":  100,
        }).
        Expect().
        Status(http.StatusCreated).
        JSON()

    tableID := createTableResp.Object().Value("id").String().Raw()

    // 2. 獲取遊戲桌列表
    suite.httpExpect.GET("/game/tables").
        WithHeader("Authorization", "Bearer "+token).
        Expect().
        Status(http.StatusOK).
        JSON().
        Array().
        Length().Gt(0)

    // 3. 加入遊戲桌
    suite.httpExpect.POST(fmt.Sprintf("/game/tables/%s/join", tableID)).
        WithHeader("Authorization", "Bearer "+token).
        Expect().
        Status(http.StatusOK)

    // 4. 獲取遊戲狀態
    suite.httpExpect.GET(fmt.Sprintf("/game/tables/%s/state", tableID)).
        WithHeader("Authorization", "Bearer "+token).
        Expect().
        Status(http.StatusOK).
        JSON().
        Object().
        ContainsKey("players")
}

func (suite *APITestSuite) TestPokerGameFlow() {
    token1 := suite.createTestUserAndGetToken()
    token2 := suite.createTestUserAndGetToken()

    // 創建遊戲桌
    tableResp := suite.httpExpect.POST("/game/tables").
        WithHeader("Authorization", "Bearer "+token1).
        WithJSON(map[string]interface{}{
            "name":        "Poker Test Table",
            "max_players": 2,
            "min_tokens":  100,
        }).
        Expect().
        Status(http.StatusCreated).
        JSON()

    tableID := tableResp.Object().Value("id").String().Raw()

    // 兩個玩家加入
    suite.httpExpect.POST(fmt.Sprintf("/game/tables/%s/join", tableID)).
        WithHeader("Authorization", "Bearer "+token1).
        Expect().Status(http.StatusOK)

    suite.httpExpect.POST(fmt.Sprintf("/game/tables/%s/join", tableID)).
        WithHeader("Authorization", "Bearer "+token2).
        Expect().Status(http.StatusOK)

    // 開始遊戲
    suite.httpExpect.POST(fmt.Sprintf("/game/tables/%s/start", tableID)).
        WithHeader("Authorization", "Bearer "+token1).
        Expect().Status(http.StatusOK)

    // 驗證遊戲狀態
    gameState := suite.httpExpect.GET(fmt.Sprintf("/game/tables/%s/state", tableID)).
        WithHeader("Authorization", "Bearer "+token1).
        Expect().
        Status(http.StatusOK).
        JSON().Object()

    gameState.Value("status").Equal("playing")
    gameState.Value("players").Array().Length().Equal(2)
    gameState.ContainsKey("current_player")
    gameState.ContainsKey("pot_amount")
}

func (suite *APITestSuite) createTestUserAndGetToken() string {
    username := "testuser_" + suite.generateRandomString(8)

    resp := suite.httpExpect.POST("/auth/register").
        WithJSON(map[string]interface{}{
            "username": username,
            "email":    username + "@example.com",
            "password": "password123",
        }).
        Expect().
        Status(http.StatusCreated).
        JSON()

    return resp.Object().Value("token").String().Raw()
}

func (suite *APITestSuite) generateRandomString(length int) string {
    // 實現隨機字符串生成
    return fmt.Sprintf("test%d", time.Now().UnixNano())
}

func TestAPITestSuite(t *testing.T) {
    suite.Run(t, new(APITestSuite))
}
```

### 階段四：自動化覆蓋率監控 (Week 7-8)

#### 1. 覆蓋率配置文件
```json
// coverage-requirements.json
{
  "global": {
    "minimum_coverage": 80.0,
    "target_coverage": 85.0
  },
  "modules": {
    "internal/game/poker": {
      "minimum_coverage": 95.0,
      "target_coverage": 98.0,
      "priority": "P0",
      "critical": true
    },
    "internal/auth": {
      "minimum_coverage": 90.0,
      "target_coverage": 95.0,
      "priority": "P0",
      "critical": true
    },
    "internal/user": {
      "minimum_coverage": 85.0,
      "target_coverage": 90.0,
      "priority": "P1",
      "critical": false
    },
    "pkg/database": {
      "minimum_coverage": 85.0,
      "target_coverage": 90.0,
      "priority": "P1",
      "critical": false
    }
  },
  "exclusions": {
    "files": [
      "**/*_mock.go",
      "**/mocks/**",
      "**/*_generated.go",
      "**/testutil/**"
    ],
    "packages": [
      "vendor",
      "docs"
    ]
  },
  "reporting": {
    "formats": ["html", "xml", "json"],
    "include_function_coverage": true,
    "include_branch_coverage": true,
    "generate_diff": true
  }
}
```

#### 2. 覆蓋率強制執行工具
```go
// scripts/enforce-coverage/main.go
package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "log"
    "os"
    "path/filepath"
    "strings"
)

type CoverageRequirements struct {
    Global struct {
        MinimumCoverage float64 `json:"minimum_coverage"`
        TargetCoverage  float64 `json:"target_coverage"`
    } `json:"global"`

    Modules map[string]struct {
        MinimumCoverage float64 `json:"minimum_coverage"`
        TargetCoverage  float64 `json:"target_coverage"`
        Priority        string  `json:"priority"`
        Critical        bool    `json:"critical"`
    } `json:"modules"`

    Exclusions struct {
        Files    []string `json:"files"`
        Packages []string `json:"packages"`
    } `json:"exclusions"`
}

type CoverageReport struct {
    OverallCoverage float64                    `json:"overall_coverage"`
    ModuleCoverage  map[string]ModuleCoverage `json:"modules"`
    Violations      []Violation               `json:"violations"`
}

type ModuleCoverage struct {
    Coverage   float64 `json:"coverage"`
    Lines      int     `json:"lines"`
    Covered    int     `json:"covered"`
    Functions  int     `json:"functions"`
    Priority   string  `json:"priority"`
}

type Violation struct {
    Module      string  `json:"module"`
    Current     float64 `json:"current_coverage"`
    Required    float64 `json:"required_coverage"`
    Priority    string  `json:"priority"`
    Critical    bool    `json:"critical"`
    Description string  `json:"description"`
}

func main() {
    var (
        configFile   = flag.String("config", "coverage-requirements.json", "Coverage requirements config file")
        coverageFile = flag.String("coverage-file", "", "Coverage summary file")
        outputFile   = flag.String("output", "", "Output report file (optional)")
        strict       = flag.Bool("strict", false, "Fail on any violation")
        format       = flag.String("format", "text", "Output format: text, json, html")
    )
    flag.Parse()

    if *coverageFile == "" {
        log.Fatal("Coverage file is required")
    }

    // 載入配置
    requirements, err := loadRequirements(*configFile)
    if err != nil {
        log.Fatalf("Failed to load requirements: %v", err)
    }

    // 解析覆蓋率報告
    report, err := parseCoverageReport(*coverageFile, requirements)
    if err != nil {
        log.Fatalf("Failed to parse coverage report: %v", err)
    }

    // 生成報告
    if err := generateReport(report, *outputFile, *format); err != nil {
        log.Fatalf("Failed to generate report: %v", err)
    }

    // 檢查違規
    if len(report.Violations) > 0 {
        fmt.Printf("發現 %d 項覆蓋率違規:\n", len(report.Violations))

        criticalViolations := 0
        for _, violation := range report.Violations {
            status := "警告"
            if violation.Critical {
                status = "嚴重"
                criticalViolations++
            }

            fmt.Printf("[%s] %s: %.1f%% < %.1f%% (%s)\n",
                status, violation.Module, violation.Current,
                violation.Required, violation.Priority)
        }

        if *strict || criticalViolations > 0 {
            fmt.Printf("\n覆蓋率檢查失敗: %d 嚴重違規\n", criticalViolations)
            os.Exit(1)
        }
    } else {
        fmt.Printf("✅ 所有模組覆蓋率符合要求 (總體覆蓋率: %.1f%%)\n", report.OverallCoverage)
    }
}

func loadRequirements(filename string) (*CoverageRequirements, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }

    var requirements CoverageRequirements
    if err := json.Unmarshal(data, &requirements); err != nil {
        return nil, err
    }

    return &requirements, nil
}

func parseCoverageReport(filename string, requirements *CoverageRequirements) (*CoverageReport, error) {
    // 實現覆蓋率報告解析邏輯
    // 這裡需要根據實際的覆蓋率文件格式進行解析

    report := &CoverageReport{
        ModuleCoverage: make(map[string]ModuleCoverage),
        Violations:     []Violation{},
    }

    // 模擬解析邏輯
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }

    lines := strings.Split(string(data), "\n")
    for _, line := range lines {
        if strings.Contains(line, "total:") {
            // 解析總體覆蓋率
            // 實際解析邏輯需要根據go tool cover的輸出格式調整
        }
    }

    // 檢查違規
    for moduleName, moduleReq := range requirements.Modules {
        if moduleCov, exists := report.ModuleCoverage[moduleName]; exists {
            if moduleCov.Coverage < moduleReq.MinimumCoverage {
                report.Violations = append(report.Violations, Violation{
                    Module:      moduleName,
                    Current:     moduleCov.Coverage,
                    Required:    moduleReq.MinimumCoverage,
                    Priority:    moduleReq.Priority,
                    Critical:    moduleReq.Critical,
                    Description: fmt.Sprintf("模組覆蓋率不足: %.1f%% < %.1f%%", moduleCov.Coverage, moduleReq.MinimumCoverage),
                })
            }
        }
    }

    return report, nil
}

func generateReport(report *CoverageReport, outputFile, format string) error {
    var output []byte
    var err error

    switch format {
    case "json":
        output, err = json.MarshalIndent(report, "", "  ")
    case "html":
        output, err = generateHTMLReport(report)
    default:
        output = generateTextReport(report)
    }

    if err != nil {
        return err
    }

    if outputFile != "" {
        return os.WriteFile(outputFile, output, 0644)
    }

    fmt.Print(string(output))
    return nil
}

func generateTextReport(report *CoverageReport) []byte {
    var sb strings.Builder

    sb.WriteString("# 測試覆蓋率報告\n\n")
    sb.WriteString(fmt.Sprintf("總體覆蓋率: %.1f%%\n\n", report.OverallCoverage))

    if len(report.Violations) > 0 {
        sb.WriteString("## 覆蓋率違規\n\n")
        for _, violation := range report.Violations {
            sb.WriteString(fmt.Sprintf("- %s: %.1f%% < %.1f%% [%s]\n",
                violation.Module, violation.Current, violation.Required, violation.Priority))
        }
        sb.WriteString("\n")
    }

    sb.WriteString("## 模組覆蓋率詳情\n\n")
    for module, coverage := range report.ModuleCoverage {
        sb.WriteString(fmt.Sprintf("- %s: %.1f%% (%d/%d lines)\n",
            module, coverage.Coverage, coverage.Covered, coverage.Lines))
    }

    return []byte(sb.String())
}

func generateHTMLReport(report *CoverageReport) ([]byte, error) {
    htmlTemplate := `
<!DOCTYPE html>
<html>
<head>
    <title>測試覆蓋率報告</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .violation { color: red; }
        .warning { color: orange; }
        .good { color: green; }
        table { border-collapse: collapse; width: 100%; }
        th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
        th { background-color: #f2f2f2; }
    </style>
</head>
<body>
    <h1>測試覆蓋率報告</h1>
    <h2>總體覆蓋率: %.1f%%</h2>
    <!-- 實際HTML生成邏輯 -->
</body>
</html>`

    return []byte(fmt.Sprintf(htmlTemplate, report.OverallCoverage)), nil
}
```

## Unity客戶端覆蓋率策略

### 1. Unity測試框架配置
```csharp
// Assets/Tests/Runtime/TestBootstrap.cs
using UnityEngine;
using UnityEngine.TestTools;
using NUnit.Framework;

public class TestBootstrap
{
    [RuntimeInitializeOnLoadMethod(RuntimeInitializeLoadType.BeforeSceneLoad)]
    static void InitializeTestEnvironment()
    {
        // 設置測試環境
        Application.runInBackground = true;

        // 禁用不必要的Unity功能以提高測試速度
        QualitySettings.vSyncCount = 0;
        Application.targetFrameRate = -1;

        // 初始化測試資料管理器
        GameObject testManager = new GameObject("TestManager");
        testManager.AddComponent<TestDataManager>();
        Object.DontDestroyOnLoad(testManager);
    }
}

// Assets/Tests/Editor/CoverageConfiguration.cs
using UnityEngine;
using UnityEditor;
using Unity.CodeCoverage;

[InitializeOnLoad]
public class CoverageConfiguration
{
    static CoverageConfiguration()
    {
        // 配置代碼覆蓋率設置
        Coverage.enabled = true;
        Coverage.includeHistoryInReport = true;
        Coverage.generateAdditionalReports = true;

        // 設置覆蓋率閾值
        var settings = CoverageSettings.instance;
        settings.minCoverage = 70f;
        settings.targetCoverage = 80f;
    }
}
```

## CI/CD 整合覆蓋率檢查

### GitHub Actions 覆蓋率工作流程
```yaml
# .github/workflows/coverage.yml
name: Coverage Check

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  coverage-check:
    runs-on: ubuntu-latest

    steps:
    - uses: actions/checkout@v3

    - name: Set up Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.19

    - name: Install dependencies
      run: |
        go mod download
        go install github.com/golang/mock/mockgen@latest

    - name: Generate mocks
      run: make generate-mocks

    - name: Run tests with coverage
      run: make test-coverage

    - name: Check coverage requirements
      run: make enforce-coverage

    - name: Upload coverage to Codecov
      uses: codecov/codecov-action@v3
      with:
        file: ./test-results/coverage/coverage.out
        flags: backend
        name: backend-coverage

    - name: Generate coverage badge
      run: |
        coverage=$(go tool cover -func=test-results/coverage/coverage.out | grep total | awk '{print $3}')
        echo "COVERAGE=$coverage" >> $GITHUB_ENV

    - name: Comment coverage on PR
      if: github.event_name == 'pull_request'
      uses: actions/github-script@v6
      with:
        script: |
          const coverage = process.env.COVERAGE;
          const body = `## 📊 測試覆蓋率報告

          **當前覆蓋率**: ${coverage}
          **目標覆蓋率**: 80%

          ${parseFloat(coverage) >= 80 ? '✅' : '❌'} 覆蓋率${parseFloat(coverage) >= 80 ? '達標' : '未達標'}

          詳細報告請查看 [Coverage Report](../actions)`;

          github.rest.issues.createComment({
            issue_number: context.issue.number,
            owner: context.repo.owner,
            repo: context.repo.repo,
            body: body
          });

    - name: Fail if coverage below threshold
      run: |
        coverage=$(go tool cover -func=test-results/coverage/coverage.out | grep total | awk '{print $3}' | sed 's/%//')
        if (( $(echo "$coverage < 80" | bc -l) )); then
          echo "Coverage $coverage% is below threshold 80%"
          exit 1
        fi
```

## 覆蓋率提升技巧

### 1. 識別覆蓋率盲點
```bash
#!/bin/bash
# scripts/find-coverage-gaps.sh

echo "🔍 尋找測試覆蓋率盲點..."

# 生成詳細覆蓋率報告
cd poker-backend
go test -coverprofile=coverage.out -covermode=set ./...

# 識別未覆蓋的函數
echo "未覆蓋的函數:"
go tool cover -func=coverage.out | grep -E "0.0%|[0-4][0-9]\.[0-9]%" | head -20

# 識別覆蓋率低的文件
echo -e "\n覆蓋率低的文件 (<70%):"
go tool cover -func=coverage.out | awk '$3 < 70.0 && $3 != "0.0%" {print $1 ": " $3}' | head -10

# 生成熱點圖
echo -e "\n生成覆蓋率熱點圖..."
go tool cover -html=coverage.out -o ../test-results/coverage/heatmap.html

echo "📊 覆蓋率分析完成，檢查 test-results/coverage/heatmap.html"
```

### 2. 測試用例生成助手
```go
// scripts/test-generator/main.go
package main

import (
    "go/ast"
    "go/parser"
    "go/token"
    "fmt"
    "strings"
)

// 自動生成基礎測試用例框架
func generateTestSkeleton(filename string) error {
    fset := token.NewFileSet()
    node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
    if err != nil {
        return err
    }

    packageName := node.Name.Name
    testPackageName := packageName

    fmt.Printf("package %s\n\n", testPackageName)
    fmt.Println("import (")
    fmt.Println("    \"testing\"")
    fmt.Println("    \"github.com/stretchr/testify/assert\"")
    fmt.Println(")")
    fmt.Println()

    // 遍歷所有函數並生成測試用例框架
    ast.Inspect(node, func(n ast.Node) bool {
        if fn, ok := n.(*ast.FuncDecl); ok && fn.Name.IsExported() {
            generateFunctionTest(fn)
        }
        return true
    })

    return nil
}

func generateFunctionTest(fn *ast.FuncDecl) {
    funcName := fn.Name.Name
    testName := "Test" + funcName

    fmt.Printf("func %s(t *testing.T) {\n", testName)
    fmt.Printf("    // TODO: Implement test for %s\n", funcName)
    fmt.Printf("    t.Run(\"Success case\", func(t *testing.T) {\n")
    fmt.Printf("        // Arrange\n")
    fmt.Printf("        // TODO: Setup test data\n\n")
    fmt.Printf("        // Act\n")
    fmt.Printf("        // TODO: Call %s\n\n", funcName)
    fmt.Printf("        // Assert\n")
    fmt.Printf("        // TODO: Verify results\n")
    fmt.Printf("    })\n\n")

    fmt.Printf("    t.Run(\"Error case\", func(t *testing.T) {\n")
    fmt.Printf("        // TODO: Test error scenarios\n")
    fmt.Printf("    })\n")
    fmt.Printf("}\n\n")
}
```

## 持續改進流程

### 1. 每週覆蓋率回顧
- 檢查覆蓋率趨勢
- 識別問題區域
- 計劃改進行動
- 更新覆蓋率目標

### 2. 覆蓋率質量評估
- 不僅關注數量，更要關注質量
- 檢查測試用例的有效性
- 確保邊界條件被覆蓋
- 驗證錯誤處理路徑

### 3. 團隊培訓計畫
- 測試驅動開發(TDD)實踐
- Mock和Stub使用技巧
- 測試設計模式
- 覆蓋率工具使用

通過這個全面的策略，我們能夠系統性地提升測試覆蓋率，確保代碼質量，並建立持續改進的測試文化。