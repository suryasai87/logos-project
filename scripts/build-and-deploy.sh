#!/bin/bash
set -euo pipefail

echo "=== LOGOS Build & Deploy ==="
echo ""

# Step 1: Build Go binaries
echo "Building Go binaries..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o bin/logos-server-linux-amd64 ./cmd/logos-server
echo "  Built: bin/logos-server-linux-amd64"

# Step 2: Build React UI (requires npm/bun connectivity)
echo "Building React UI..."
cd ui
if [ -d "node_modules" ]; then
  npm run build
else
  echo "  WARNING: node_modules not found. Run 'npm install' first."
  echo "  Skipping UI build - server will run in API-only mode."
  cd ..
  # Ensure placeholder static exists for embed
  mkdir -p cmd/logos-server/static
  echo '<!DOCTYPE html><html><body><h1>LOGOS API Server</h1><p>UI not built. Run: cd ui && npm install && npm run build</p></body></html>' > cmd/logos-server/static/index.html
fi
cd ..

# Step 3: Copy UI build to embed directory
if [ -d "ui/dist" ]; then
  rm -rf cmd/logos-server/static
  cp -r ui/dist cmd/logos-server/static
  echo "  UI build copied to embed directory"
fi

# Step 4: Deploy to Databricks
echo "Deploying to Databricks..."
cd deploy/databricks

# Upload files
databricks workspace mkdirs /Apps/logos-project --profile DEFAULT 2>/dev/null || true
databricks workspace import-dir ../../ /Apps/logos-project --profile DEFAULT --overwrite 2>/dev/null || true

# Deploy the app
databricks apps deploy logos --profile DEFAULT 2>/dev/null || {
  echo "  App deploy failed - may need to create first"
  databricks apps create logos --profile DEFAULT --description "LOGOS Ontology Engine" 2>/dev/null || true
  databricks apps deploy logos --profile DEFAULT
}

echo ""
echo "=== LOGOS deployed! ==="
