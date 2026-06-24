#!/bin/bash
SERVER_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0;0m'

echo -e "${BLUE}=== HTTP Resurgence Verification ===${NC}\n"

# Exercise 1: /method-inspector
echo -e "${BLUE}[Exercise 1: /method-inspector]${NC}"
R1=$(curl -s -X GET "$SERVER_URL/method-inspector")
if [[ "$R1" == *"GET"* ]]; then echo -e "${GREEN}✔ PASS: GET detected${NC}"; else echo -e "${RED}✘ FAIL: got '$R1'${NC}"; fi
R1P=$(curl -s -X POST "$SERVER_URL/method-inspector")
if [[ "$R1P" == *"POST"* ]]; then echo -e "${GREEN}✔ PASS: POST detected${NC}"; else echo -e "${RED}✘ FAIL: got '$R1P'${NC}"; fi


# Exercise 2: /echo
echo -e "\n${BLUE}[Exercise 2: /echo]${NC}"
R2=$(curl -s -X POST -d "Hello Go" "$SERVER_URL/echo")
if [[ "$R2" == *"Hello Go"* ]]; then echo -e "${GREEN}✔ PASS: body echoed${NC}"; else echo -e "${RED}✘ FAIL: got '$R2'${NC}"; fi
R2G=$(curl -s -o /dev/null -w "%{http_code}" -X GET "$SERVER_URL/echo")
if [ "$R2G" == "405" ]; then echo -e "${GREEN}✔ PASS: GET blocked with 405${NC}"; else echo -e "${RED}✘ FAIL: expected 405 got $R2G${NC}"; fi


# Exercise 3: /headers
echo -e "\n${BLUE}[Exercise 3: /headers]${NC}"
R3=$(curl -s -H "X-Custom-Token: abc123" "$SERVER_URL/headers")
if [[ "$R3" == *"abc123"* ]]; then echo -e "${GREEN}✔ PASS: header echoed${NC}"; else echo -e "${RED}✘ FAIL: got '$R3'${NC}"; fi
R3E=$(curl -s "$SERVER_URL/headers")
if [[ "$R3E" == *"missing"* || "$R3E" == *"Missing"* ]]; then echo -e "${GREEN}✔ PASS: missing header handled${NC}"; else echo -e "${RED}✘ FAIL: got '$R3E'${NC}"; fi

# Exercise 5: /status
echo -e "\n${BLUE}[Exercise 5: /status]${NC}"
R5=$(curl -s -o /dev/null -w "%{http_code}" "$SERVER_URL/status?code=404")
if [ "$R5" == "404" ]; then echo -e "${GREEN}✔ PASS: 404 returned${NC}"; else echo -e "${RED}✘ FAIL: expected 404 got $R5${NC}"; fi
R5B=$(curl -s -o /dev/null -w "%{http_code}" "$SERVER_URL/status?code=banana")
if [ "$R5B" == "400" ]; then echo -e "${GREEN}✔ PASS: bad code returns 400${NC}"; else echo -e "${RED}✘ FAIL: expected 400 got $R5B${NC}"; fi
