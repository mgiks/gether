set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64
go build -o build/email-service ./services/cmd/email-service/*.go
