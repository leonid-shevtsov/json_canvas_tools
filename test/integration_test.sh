#!/bin/bash

# Integration test suite for canvas_tool
# Tests all major functionality including conversions, file I/O, and error handling

set -e  # Exit on any error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test counters
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Helper functions
print_header() {
    echo -e "\n${BLUE}=== $1 ===${NC}"
}

print_test() {
    echo -e "${YELLOW}Testing: $1${NC}"
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
}

print_success() {
    echo -e "${GREEN}✓ PASS${NC}"
    PASSED_TESTS=$((PASSED_TESTS + 1))
}

print_failure() {
    echo -e "${RED}✗ FAIL: $1${NC}"
    FAILED_TESTS=$((FAILED_TESTS + 1))
}

print_summary() {
    echo -e "\n${BLUE}=== Test Summary ===${NC}"
    echo -e "Total tests: $TOTAL_TESTS"
    echo -e "${GREEN}Passed: $PASSED_TESTS${NC}"
    echo -e "${RED}Failed: $FAILED_TESTS${NC}"

    if [ $FAILED_TESTS -eq 0 ]; then
        echo -e "\n${GREEN}All tests passed! 🎉${NC}"
        exit 0
    else
        echo -e "\n${RED}Some tests failed! 😞${NC}"
        exit 1
    fi
}

# Clean up function
cleanup() {
    rm -f test/output_*.canvas test/output_*.txt test/output_*.md
}

# Set up test environment
setup() {
    echo -e "${BLUE}Setting up test environment...${NC}"

    # Build the tool if it doesn't exist
    if [ ! -f "../jct" ]; then
        echo "Building jct..."
        cd .. && GOEXPERIMENT=jsonv2 go build -o jct jct.go && cd test
    fi

    # Create output directory
    mkdir -p test_outputs
}

# Test 1: Help functionality
test_help() {
    print_test "Help functionality"

    if ../jct --help | grep -q "jct (JSON Canvas Tool)"; then
        print_success
    else
        print_failure "Help output not found"
    fi
}

# Test 2: Canvas to Markdown conversion
test_canvas_to_markdown() {
    print_test "Canvas to Markdown conversion"

    ../jct --from sample_canvas.canvas --to-format markdown > test_outputs/canvas_to_markdown.txt

    # Check if all expected content is present (order and nesting don't matter)
    expected_content=("Group Node" "example.md" "https://example.com" "Root Task" "Subtask 1" "Outside Group")
    all_found=true

    for content in "${expected_content[@]}"; do
        if ! grep -q "$content" test_outputs/canvas_to_markdown.txt; then
            all_found=false
            break
        fi
    done

    if [ "$all_found" = true ]; then
        print_success
    else
        print_failure "Canvas to markdown output doesn't contain all expected content"
        echo "Expected content:"
        printf '%s\n' "${expected_content[@]}"
        echo "Got:"
        cat test_outputs/canvas_to_markdown.txt
    fi
}

# Test 3: Text to Canvas conversion
test_text_to_canvas() {
    print_test "Text to Canvas conversion"

    ../jct --from sample_text.txt --to-format canvas > test_outputs/text_to_canvas.canvas

    # Replace UUIDs with placeholders for comparison
    sed 's/"id": "[^"]*"/"id": "UUID_PLACEHOLDER"/g' test_outputs/text_to_canvas.canvas > test_outputs/text_to_canvas_normalized.canvas

    if diff -w test_outputs/text_to_canvas_normalized.canvas expected_text_to_canvas.canvas > /dev/null; then
        print_success
    else
        print_failure "Text to canvas output doesn't match expected"
        echo "Expected:"
        cat expected_text_to_canvas.canvas
        echo "Got:"
        cat test_outputs/text_to_canvas_normalized.canvas
    fi
}

# Test 4: Canvas validation and pretty-printing
test_canvas_validation() {
    print_test "Canvas validation and pretty-printing"

    ../jct --from sample_canvas.canvas --to-format canvas > test_outputs/canvas_validation.canvas

    # Check if output is valid JSON
    if python3 -m json.tool test_outputs/canvas_validation.canvas > /dev/null 2>&1; then
        print_success
    else
        print_failure "Canvas validation output is not valid JSON"
    fi
}

# Test 5: Stdin to stdout conversion (text to markdown)
test_stdin_stdout() {
    print_test "Stdin to stdout conversion (text to markdown)"

    output=$(cat sample_text.txt | ../jct --to-format markdown)

    # Check if output contains expected markdown format
    if echo "$output" | grep -q "^- \[ \]"; then
        print_success
    else
        print_failure "Stdin to stdout conversion failed"
        echo "Output: $output"
    fi
}

# Test 6: File to file conversion
test_file_to_file() {
    print_test "File to file conversion"

    ../jct --from sample_text.txt --to test_outputs/file_to_file.canvas

    if [ -f test_outputs/file_to_file.canvas ]; then
        # Check if output is valid JSON
        if python3 -m json.tool test_outputs/file_to_file.canvas > /dev/null 2>&1; then
            print_success
        else
            print_failure "File to file output is not valid JSON"
        fi
    else
        print_failure "Output file was not created"
    fi
}

# Test 7: Auto-detection of input format
test_auto_detection() {
    print_test "Auto-detection of input format"

    # Test JSON auto-detection
    output1=$(cat sample_canvas.canvas | ../jct --to-format markdown)
    if echo "$output1" | grep -q "^- \[ \]"; then
        print_success "JSON auto-detection works"
    else
        print_failure "JSON auto-detection failed"
    fi

    # Test text auto-detection
    output2=$(cat sample_text.txt | ../jct --to-format canvas)
    if echo "$output2" | grep -q '"nodes"'; then
        print_success "Text auto-detection works"
    else
        print_failure "Text auto-detection failed"
    fi
}

# Test 8: Error handling for invalid input
test_error_handling() {
    print_test "Error handling for invalid input"

    # Test invalid JSON
    if ../jct --from-format canvas --to-format markdown <<< "invalid json" 2>&1 | grep -q "error\|Error"; then
        print_success "Invalid JSON error handling works"
    else
        print_failure "Invalid JSON error handling failed"
    fi

    # Test invalid format
    if ../jct --from-format invalid --to-format markdown 2>&1 | grep -q "invalid input format"; then
        print_success "Invalid format error handling works"
    else
        print_failure "Invalid format error handling failed"
    fi
}

# Test 9: Empty input handling
test_empty_input() {
    print_test "Empty input handling"

    output=$(echo "" | ../jct --to-format canvas)

    if echo "$output" | grep -q '"nodes": \[\]'; then
        print_success
    else
        print_failure "Empty input handling failed"
        echo "Output: $output"
    fi
}

# Test 10: Complex canvas with multiple node types
test_complex_canvas() {
    print_test "Complex canvas with multiple node types"

    # Create a complex canvas with multiline text
    complex_canvas='{
      "nodes": [
        {
          "id": "1",
          "type": "text",
          "x": 0,
          "y": 0,
          "width": 300,
          "height": 60,
          "text": "Multiline\nTask\nDescription"
        },
        {
          "id": "2",
          "type": "group",
          "x": 0,
          "y": 0,
          "width": 300,
          "height": 100,
          "label": "Group with children"
        }
      ],
      "edges": []
    }'

    output=$(echo "$complex_canvas" | ../jct --to-format markdown)

    # Check for multiline handling
    if echo "$output" | grep -A 2 "Multiline" | grep -q "Task"; then
        print_success
    else
        print_failure "Complex canvas handling failed"
        echo "Output: $output"
    fi
}

# Main test runner
main() {
    echo -e "${BLUE}Starting Canvas Tool Integration Tests${NC}"
    echo "=========================================="

    # Set up test environment
    setup

    # Run all tests
    test_help
    test_canvas_to_markdown
    test_text_to_canvas
    test_canvas_validation
    test_stdin_stdout
    test_file_to_file
    test_auto_detection
    test_error_handling
    test_empty_input
    test_complex_canvas

    # Clean up
    cleanup

    # Print summary
    print_summary
}

# Run main function
main "$@"
