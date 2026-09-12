CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/email-service ./services/email-service/cmd/*.go
