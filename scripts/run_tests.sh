#!/bin/bash
# Quick Test Runner Script for Core Bank Concurrent Tests
# Usage: ./run_tests.sh [option]

set -e

cd "$(dirname "$0")"

echo "═══════════════════════════════════════════════════════════════"
echo "  Core Bank Concurrent Testing Suite"
echo "═══════════════════════════════════════════════════════════════"
echo ""

# Ensure dependencies are installed
echo "[1/4] Installing/verifying dependencies..."
go get -d github.com/stretchr/testify >/dev/null 2>&1 || true
go mod tidy >/dev/null 2>&1 || true
echo "✓ Dependencies ready"
echo ""

# List available tests
echo "[2/4] Available tests:"
echo "────────────────────────────────────────────────────────────────"
go test -list . ./internal/service 2>/dev/null | grep -E "^(Test|Benchmark)" || true
echo ""

# Run tests based on argument
case "${1:-all}" in
    "race")
        echo "[3/4] Running tests WITH race detector..."
        echo "────────────────────────────────────────────────────────────────"
        go test -race -v -timeout 10m ./internal/service
        ;;
    "verbose")
        echo "[3/4] Running tests (verbose)..."
        echo "────────────────────────────────────────────────────────────────"
        go test -v -timeout 10m ./internal/service
        ;;
    "quick")
        echo "[3/4] Running tests (quick - no race detector)..."
        echo "────────────────────────────────────────────────────────────────"
        go test -timeout 5m ./internal/service
        ;;
    "benchmark")
        echo "[3/4] Running benchmark..."
        echo "────────────────────────────────────────────────────────────────"
        go test -bench=BenchmarkConcurrentTransfers -benchtime=10s ./internal/service
        ;;
    "specific")
        if [ -z "$2" ]; then
            echo "Usage: $0 specific TestName"
            echo "Examples:"
            echo "  $0 specific TestConcurrentTransfers"
            echo "  $0 specific TestConcurrentTransfersWithIdempotency"
            exit 1
        fi
        echo "[3/4] Running $2..."
        echo "────────────────────────────────────────────────────────────────"
        go test -run "$2" -v ./internal/service
        ;;
    *)
        echo "[3/4] Running ALL concurrent tests (standard)..."
        echo "────────────────────────────────────────────────────────────────"
        go test -v ./internal/service
        ;;
esac

echo ""
echo "[4/4] Test run complete!"
echo "═══════════════════════════════════════════════════════════════"
echo ""
echo "Available commands:"
echo "  ./run_tests.sh           - Run all tests"
echo "  ./run_tests.sh race      - Run with race detector (recommended)"
echo "  ./run_tests.sh verbose   - Run with verbose output"
echo "  ./run_tests.sh quick     - Run quickly (no race detector)"
echo "  ./run_tests.sh benchmark - Run performance benchmark"
echo "  ./run_tests.sh specific TestName - Run specific test"
echo ""
