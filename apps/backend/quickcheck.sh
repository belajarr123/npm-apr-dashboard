#!/bin/bash

# Quick Patch Script - Hapus file Gin handler yang lama
# Jalankan ini dari folder apps/backend atau backend

echo "=========================================="
echo "  Quick Patch - Hapus Old Gin Handler"
echo "=========================================="
echo ""

if [ -f "internal/apm-dashboard/handler/apm_handler.go" ]; then
    # Check if it's the Gin version
    if grep -q "github.com/gin-gonic/gin" "internal/apm-dashboard/handler/apm_handler.go"; then
        echo "Menghapus old Gin handler..."
        rm -f internal/apm-dashboard/handler/apm_handler.go
        echo "✅ apm_handler.go (Gin) dihapus"
    else
        echo "⚠️  apm_handler.go ada tapi bukan versi Gin"
        echo "   File tidak dihapus untuk keamanan"
    fi
else
    echo "✓ Tidak ada apm_handler.go (sudah bersih)"
fi

echo ""
echo "File handler APM yang ada:"
ls -la internal/apm-dashboard/handler/

echo ""
echo "=========================================="
echo "✅ Selesai!"
echo "=========================================="
echo ""
echo "Sekarang coba build lagi:"
echo "  docker build -t ndr-apm-backend ."