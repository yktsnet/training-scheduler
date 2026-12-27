.PHONY: build test clean dev-back dev-front dev-dist

# Build the single binary (with the frontend embedded)
# Order: frontend build -> copy dist -> go build
build:
	cd frontend && npm ci && npm run build
	rm -rf backend/dist
	cp -r frontend/dist backend/dist
	cd backend && go build -o training-app .

# Run the tests (no extra dependencies, standard library only)
test:
	cd backend && go test ./internal/... -v -count=1

# Remove the binary and dist
clean:
	rm -f backend/training-app
	rm -rf backend/dist

# Development: frontend (Vite dev server, port 5173)
dev-front:
	cd frontend && npm run dev

# Development: start the backend alone (port 5000)
# Note: backend/dist is needed because of go:embed. Run make dev-dist first the first time
dev-back:
	cd backend && go run main.go

# Development: create a stub of backend/dist (the minimum for go run to pass)
dev-dist:
	mkdir -p backend/dist
	echo '<!DOCTYPE html><html><body>dev mode - open http://localhost:5173</body></html>' > backend/dist/index.html
