#!/bin/bash

# Poker Game Backend API Test Script
# Usage: ./scripts/test_api.sh

set -e

BASE_URL="http://localhost:8080"
API_URL="$BASE_URL/api/v1"

echo "🃏 Testing Poker Game Backend API"
echo "=================================="

# Test 1: Health Check
echo "1️⃣  Testing health check..."
curl -s "$BASE_URL/health" | jq '.'

# Test 2: API Test Endpoint
echo -e "\n2️⃣  Testing API endpoint..."
curl -s "$API_URL/test" | jq '.'

# Test 3: Create Table
echo -e "\n3️⃣  Creating a test table..."
TABLE_RESPONSE=$(curl -s -X POST "$API_URL/tables" \
  -H "Content-Type: application/json" \
  -d '{
    "table_name": "Test High Stakes",
    "max_players": 6,
    "small_blind": 10,
    "big_blind": 20,
    "creator_id": "test-user-123"
  }')

echo "$TABLE_RESPONSE" | jq '.'
TABLE_ID=$(echo "$TABLE_RESPONSE" | jq -r '.table_id')

if [ "$TABLE_ID" != "null" ]; then
    echo "✅ Table created with ID: $TABLE_ID"
else
    echo "❌ Failed to create table"
    exit 1
fi

# Test 4: List Tables
echo -e "\n4️⃣  Listing all tables..."
curl -s "$API_URL/tables" | jq '.'

# Test 5: Get Specific Table
echo -e "\n5️⃣  Getting table details..."
curl -s "$API_URL/tables/$TABLE_ID" | jq '.'

# Test 6: Join Table
echo -e "\n6️⃣  Joining the table as Player 1..."
JOIN_RESPONSE=$(curl -s -X POST "$API_URL/tables/join" \
  -H "Content-Type: application/json" \
  -d "{
    \"table_id\": \"$TABLE_ID\",
    \"user_id\": \"player1\",
    \"nickname\": \"Alice\",
    \"buy_in_amount\": 1000
  }")

echo "$JOIN_RESPONSE" | jq '.'

# Test 7: Join Table as Second Player
echo -e "\n7️⃣  Joining the table as Player 2..."
JOIN_RESPONSE2=$(curl -s -X POST "$API_URL/tables/join" \
  -H "Content-Type: application/json" \
  -d "{
    \"table_id\": \"$TABLE_ID\",
    \"user_id\": \"player2\",
    \"nickname\": \"Bob\",
    \"buy_in_amount\": 1000
  }")

echo "$JOIN_RESPONSE2" | jq '.'

# Test 8: Get Game State
echo -e "\n8️⃣  Getting current game state..."
curl -s "$API_URL/tables/$TABLE_ID/state" | jq '.'

# Test 9: Make a Move (if game is active)
echo -e "\n9️⃣  Attempting to make a move..."
MOVE_RESPONSE=$(curl -s -X POST "$API_URL/tables/action" \
  -H "Content-Type: application/json" \
  -d "{
    \"table_id\": \"$TABLE_ID\",
    \"user_id\": \"player1\",
    \"action\": \"call\",
    \"amount\": 0
  }")

echo "$MOVE_RESPONSE" | jq '.'

# Test 10: Leave Table
echo -e "\n🔟 Leaving the table..."
LEAVE_RESPONSE=$(curl -s -X POST "$API_URL/tables/leave" \
  -H "Content-Type: application/json" \
  -d "{
    \"table_id\": \"$TABLE_ID\",
    \"user_id\": \"player1\"
  }")

echo "$LEAVE_RESPONSE" | jq '.'

echo -e "\n✅ API testing completed!"
echo "🎮 Server is ready for Unity integration"