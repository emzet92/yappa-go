#!/usr/bin/env bash

BASE_URL="http://localhost:8080"

echo "=== 1. Create room ==="
CREATE_RESPONSE=$(curl -X POST "$BASE_URL/rooms" -H "Content-Type: application/json" -d '{"roomName":"Planning Poker","ownerName":"Mati"}')

echo "$CREATE_RESPONSE"
echo

ROOM_ID=$(echo "$CREATE_RESPONSE" | jq -r '.id.value')
OWNER_ID=$(echo "$CREATE_RESPONSE" | jq -r '.participants | to_entries[0].key')

echo "Room ID: $ROOM_ID"
echo "Owner Participant ID: $OWNER_ID"
echo

echo "=== 2. Get room ==="
curl "$BASE_URL/rooms/$ROOM_ID" | jq
echo

echo "=== 3. Join room ==="
JOIN_RESPONSE=$(curl -X POST "$BASE_URL/rooms/$ROOM_ID/join" -H "Content-Type: application/json" -d '{"name":"Alice"}')

echo "$JOIN_RESPONSE" | jq
echo

ALICE_ID=$(echo "$JOIN_RESPONSE" | jq -r '.participants | to_entries[] | select(.value.name=="Alice") | .key')

echo "Alice Participant ID: $ALICE_ID"
echo

echo "=== 4. Start voting ==="
curl  -X POST "$BASE_URL/rooms/$ROOM_ID/start" | jq
echo

echo "=== 5. Owner vote ==="
curl -X POST "$BASE_URL/rooms/$ROOM_ID/vote" -H "Content-Type: application/json" -d "{"participantId":"$OWNER_ID","value":"5"}" | jq
echo

echo "=== 6. Alice vote ==="
curl -X POST "$BASE_URL/rooms/$ROOM_ID/vote" -H "Content-Type: application/json" -d "{"participantId":"$ALICE_ID","value":"8"}" | jq
echo

echo "=== 7. Reveal votes ==="
curl -X POST "$BASE_URL/rooms/$ROOM_ID/reveal" | jq
echo

echo "=== 8. Final room state ==="
curl "$BASE_URL/rooms/$ROOM_ID" | jq
echo
