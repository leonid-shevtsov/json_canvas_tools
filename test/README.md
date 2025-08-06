# Integration Test Suite

This directory contains a comprehensive integration test suite for the jct (JSON Canvas Tool).

## Test Files

- `integration_test.sh` - Main test script that runs all integration tests
- `sample_canvas.json` - Sample canvas file for testing canvas-to-markdown conversion
- `sample_text.txt` - Sample text file for testing text-to-canvas conversion
- `expected_canvas_to_markdown.txt` - Expected output for canvas-to-markdown test
- `expected_text_to_canvas.json` - Expected output for text-to-canvas test (with UUID placeholders)

## Running the Tests

From the project root directory:

```bash
cd test
./integration_test.sh
```

Or from the test directory:

```bash
./integration_test.sh
```

## Test Coverage

The integration test suite covers:

### 1. Basic Functionality

- ✅ Help functionality (`--help`)
- ✅ Canvas to Markdown conversion
- ✅ Text to Canvas conversion
- ✅ Canvas validation and pretty-printing

### 2. I/O Operations

- ✅ Stdin to stdout conversion
- ✅ File to file conversion
- ✅ File to stdout conversion
- ✅ Stdin to file conversion

### 3. Auto-detection

- ✅ JSON format auto-detection
- ✅ Text format auto-detection
- ✅ File extension-based detection

### 4. Error Handling

- ✅ Invalid JSON input
- ✅ Invalid format specification
- ✅ Empty input handling

### 5. Edge Cases

- ✅ Complex canvas with multiple node types
- ✅ Multiline text handling
- ✅ Different node types (text, group, file, URL)

## Test Output

The test script provides:

- Colored output for easy reading
- Detailed error messages with expected vs actual output
- Test summary with pass/fail counts
- Automatic cleanup of test artifacts

## Test Artifacts

During testing, temporary files are created in `test_outputs/` directory:

- `canvas_to_markdown.txt` - Output from canvas-to-markdown test
- `text_to_canvas.json` - Output from text-to-canvas test
- `text_to_canvas_normalized.json` - Normalized version with UUID placeholders
- `canvas_validation.json` - Output from canvas validation test
- `file_to_file.json` - Output from file-to-file conversion test

These files are automatically cleaned up after the tests complete.

## Requirements

- Bash shell
- Python3 (for JSON validation)
- Go (for building the tool)
- `diff` command (for output comparison)

## Adding New Tests

To add a new test:

1. Add a new test function in `integration_test.sh`
2. Call it from the `main()` function
3. Add any required test resources (input files, expected output)
4. Update this README with the new test description

Example test function:

```bash
test_new_feature() {
    print_test "New feature test"

    # Your test logic here
    output=$(../jct --some-flag input.txt)

    if echo "$output" | grep -q "expected pattern"; then
        print_success
    else
        print_failure "New feature test failed"
        echo "Output: $output"
    fi
}
```
