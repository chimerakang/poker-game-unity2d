# TCP Bridge Protocol Tests

## 📋 Test Suite Overview

This directory contains comprehensive tests for the TCP Bridge Server's JSON protocol implementation and backward compatibility.

## ✅ Test Results Summary (2025-10-06)

### JSON Protocol Tests
**Status**: ✅ All Passed

| Test Case | Action | Amount | Result |
|-----------|--------|--------|--------|
| Test 1 | fold | 0 | ✅ Pass |
| Test 2 | check | 0 | ✅ Pass |
| Test 3 | call | 100 | ✅ Pass |
| Test 4 | bet | 50 | ✅ Pass |
| Test 5 | raise | 200 | ✅ Pass |
| Test 6 | all_in | 0 | ✅ Pass |

**Result**: 6/6 tests passed

### Legacy Protocol Tests (Backward Compatibility)
**Status**: ✅ All Passed

| Test Case | Legacy Code | Description | Result |
|-----------|-------------|-------------|--------|
| Test 1 | `0\n` | Fold action | ✅ Pass |
| Test 2 | `1\n` | Check action | ✅ Pass |
| Test 3 | `2 100\n` | Bet with amount | ✅ Pass |
| Test 4 | `3\n` | All-in action | ✅ Pass |
| Test 5 | `100\n` | Game start | ✅ Pass |

**Result**: 5/5 tests passed

## 🧪 Test Files

### 1. `test_actual_bridge.go`
**Purpose**: Comprehensive JSON protocol test against live TCP bridge server

**Usage**:
```bash
# Terminal 1: Start TCP Bridge Server
go run tcp_bridge_server.go

# Terminal 2: Run test
go run tests/test_actual_bridge.go
```

**Tests**:
- All 6 player actions (fold, check, call, bet, raise, all_in)
- JSON serialization/deserialization
- Response format validation

### 2. `test_legacy_protocol.go`
**Purpose**: Verify backward compatibility with old numeric protocol

**Usage**:
```bash
# Terminal 1: Start TCP Bridge Server
go run tcp_bridge_server.go

# Terminal 2: Run test
go run tests/test_legacy_protocol.go
```

**Tests**:
- Legacy numeric action codes (0, 1, 2, 3)
- Legacy game start (100)
- Response compatibility

### 3. `quick_client.go`
**Purpose**: Quick smoke test for single JSON action

**Usage**:
```bash
# Terminal 1: Start TCP Bridge Server
go run tcp_bridge_server.go

# Terminal 2: Run quick test
go run tests/quick_client.go
```

### 4. `test_json_protocol.go`
**Purpose**: Self-contained test with embedded test server

**Usage**:
```bash
go run tests/test_json_protocol.go
```

**Features**:
- Starts own test server
- Tests both JSON and legacy protocols
- No external dependencies

### 5. `final_protocol_test.go`
**Purpose**: Final validation test with embedded server

**Usage**:
```bash
go run tests/final_protocol_test.go
```

## 🔍 Protocol Specification

### JSON Protocol (New)

**Request Format**:
```json
{
  "action": "fold|check|call|bet|raise|all_in",
  "amount": 0
}
```

**Response Format**:
```
:G:Which player turn|<player_name>:G:Table state|Name:<table>:Cards:<cards>:TokensInGame:<amount>:CurrentBid:<bid>
```

### Legacy Protocol (Backward Compatible)

**Request Format**:
```
<action_code> [amount]
```

Where:
- `0` = Fold
- `1` = Check
- `2 <amount>` = Bet/Raise
- `3` = All-in
- `100` = Start game

**Response Format**: Same as JSON protocol

## 📊 Test Coverage

### Functionality Tested
- ✅ JSON parsing and validation
- ✅ All player action types
- ✅ Amount handling (0 and positive values)
- ✅ Legacy protocol backward compatibility
- ✅ Response format consistency
- ✅ Network communication reliability
- ✅ Newline termination handling

### Edge Cases
- ✅ Zero amount actions (fold, check, all_in)
- ✅ Non-zero amounts (call, bet, raise)
- ✅ Legacy numeric codes
- ✅ Connection handling
- ✅ Response parsing

## 🚀 Running All Tests

```bash
# Start TCP Bridge Server
go run tcp_bridge_server.go &

# Wait for server to start
sleep 2

# Run all tests
echo "=== JSON Protocol Test ==="
go run tests/test_actual_bridge.go

echo -e "\n=== Legacy Protocol Test ==="
go run tests/test_legacy_protocol.go

echo -e "\n=== Quick Smoke Test ==="
go run tests/quick_client.go

# Stop server
killall tcp_bridge_server
```

## 📝 Notes

### Recent Changes (af04931)
- Refactored player action communication to JSON format
- Maintained backward compatibility with legacy protocol
- Added newline termination for responses (tcp_bridge_server.go:125-128)

### Security (10d0a60)
- Implemented card filtering to prevent opponent hand visibility
- Enhanced data validation

## 🔧 Troubleshooting

### Port Already in Use
```bash
# Kill processes on ports 6937-6938
lsof -ti:6937,6938 | xargs kill -9
```

### Connection Refused
Ensure TCP Bridge Server is running on the correct ports:
- Menu Server: `:6937`
- Game Server: `:6938`

### Test Timeouts
Increase timeout values in test files if needed (default: 2-3 seconds)

## ✨ Next Steps

- [ ] Add performance benchmarks
- [ ] Add stress testing (concurrent connections)
- [ ] Add integration tests with actual backend API
- [ ] Add automated CI/CD test pipeline
