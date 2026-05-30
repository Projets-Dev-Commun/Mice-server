# Mice-server
Backend of the Mice application

## project structure

```plaintext
Mice-server/
├── cmd/
│   └── api/
│       └── main.go     # entry point
├── internal/
|   └── config/         # Env variables
|   └── handler/        # http functions 
|   └── reposiroty/     # SQL functions and requests
|   └── service/        # server logic or data process
├── pkg/
|   └── models/
├── go.mod
└── go.sum
```

## Process Logic
```plaintext
http -> handler <-> service <-> repository
```