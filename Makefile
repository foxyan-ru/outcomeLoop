run:
	go run ./cmd/gateway
demo:
	curl -s -X POST localhost:8080/v1/workflows/execute -H 'Content-Type: application/json' -d @examples/request.json
eval:
	go run ./cmd/outcomeloop evaluate --dataset datasets/support_cases.jsonl --workflow support_refund_request --compare route-frontier route-task
test:
	go test ./...
