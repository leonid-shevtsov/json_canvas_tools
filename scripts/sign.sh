#!/bin/bash

# Code signing script for goreleaser
# This script signs macOS binaries to avoid "impossible to verify" warnings

set -e

# Check if we're on macOS and have a certificate
if [[ "$OSTYPE" == "darwin"* ]]; then
    # Check if we have a valid certificate
    if security find-identity -v -p codesigning | grep -q "Developer ID Application"; then
        echo "Found Developer ID certificate, signing binaries..."

        # Read files from stdin and sign them
        while IFS= read -r file; do
            if [[ -f "$file" ]]; then
                echo "Signing: $file"
                codesign --force --options runtime --sign "Developer ID Application" "$file"
            fi
        done
    else
        echo "No Developer ID certificate found. Binaries will not be signed."
        echo "To sign binaries, you need a Developer ID Application certificate."
        echo "You can get one from Apple Developer Program."
        echo "For now, continuing without signing..."
    fi
else
    echo "Not on macOS, skipping code signing"
fi
