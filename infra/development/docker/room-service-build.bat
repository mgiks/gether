set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64
go build -o build/room-service ./services/cmd/room-service/*.go
