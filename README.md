## Build

```bash
make build
```

## Run

```bash
make run
```

## Build Docker image

```bash
docker build \
  --build-arg VERSION=$(git describe --tags --abbrev=0 2>/dev/null || echo "0.0.0") \
  --build-arg COMMIT_SHA=$(git rev-parse --short HEAD 2>/dev/null || echo "0000000") \
  --build-arg BUILD_ENV=development \
  -t deployment-demo .
```

## Run Docker image

```bash
docker run -p 8080:8080 deployment-demo
```
