# API Testing Guide

This document contains curl commands to test the Image Compression HTTP server.

## Prerequisites

1. Start the server:
```bash
go run main.go
```

2. Have a test image file ready (e.g., `test.jpg`, `test.png`)

## Test Commands

### 1. Health Check

```bash
curl -X GET http://localhost:3000/health
```

**Expected Response:**
```json
{"status":"ok"}
```

### 2. Get API Information

```bash
curl -X GET http://localhost:3000/
```

### 3. Basic Image Compression

Compress an image with default settings (quality: 85, no resize):

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -o compressed_default.jpg
```

### 4. Compression with Custom Quality

Compress with lower quality (smaller file size):

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "quality=50" \
  -o compressed_quality50.jpg
```

Compress with higher quality (larger file size):

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "quality=95" \
  -o compressed_quality95.jpg
```

### 5. Compression with Resizing

Resize to maximum width of 1920px (maintains aspect ratio):

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "maxWidth=1920" \
  -o compressed_width1920.jpg
```

Resize to maximum height of 1080px:

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "maxHeight=1080" \
  -o compressed_height1080.jpg
```

Resize to specific dimensions (both width and height):

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "maxWidth=800" \
  -F "maxHeight=600" \
  -o compressed_800x600.jpg
```

### 6. Format Conversion

Convert JPEG to PNG:

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "format=png" \
  -o converted.png
```

Convert PNG to JPEG:

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.png" \
  -F "format=jpeg" \
  -F "quality=90" \
  -o converted.jpg
```

### 7. Combined Options

Compress with quality, resize, and format conversion:

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "quality=75" \
  -F "maxWidth=1920" \
  -F "maxHeight=1080" \
  -F "format=jpeg" \
  -o compressed_full.jpg
```

### 8. View Response Headers

View compression metadata in response headers:

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "quality=75" \
  -i \
  -o compressed_with_headers.jpg
```

**Expected Headers:**
```
X-Original-Size: 1234567
X-Compressed-Size: 456789
X-Compression-Ratio: 37.04%
X-Original-Format: jpeg
```

### 9. Error Cases

#### Missing Image File

```bash
curl -X POST http://localhost:3000/compress \
  -v
```

**Expected Response:** 400 Bad Request

#### Invalid Quality Value

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "quality=150" \
  -o test.jpg
```

**Note:** Quality will be clamped to valid range (1-100)

#### Invalid Format

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@test.jpg" \
  -F "format=webp" \
  -v
```

**Expected Response:** 400 Bad Request (webp not supported as output)

#### Non-Image File

```bash
curl -X POST http://localhost:3000/compress \
  -F "image=@README.md" \
  -v
```

**Expected Response:** 400 Bad Request

## Testing Script

Save the following as `test.sh` and make it executable:

```bash
#!/bin/bash

SERVER_URL="http://localhost:3000"
TEST_IMAGE="test.jpg"

echo "Testing Image Compression API..."
echo "================================"
echo ""

# Health check
echo "1. Health Check:"
curl -s -X GET "$SERVER_URL/health" | jq .
echo ""

# Basic compression
echo "2. Basic Compression:"
curl -s -X POST "$SERVER_URL/compress" \
  -F "image=@$TEST_IMAGE" \
  -F "quality=75" \
  -o compressed_test.jpg \
  -w "\nOriginal Size: %{size_upload} bytes\nCompressed Size: %{size_download} bytes\n"
echo ""

# With headers
echo "3. Compression with Metadata:"
curl -s -X POST "$SERVER_URL/compress" \
  -F "image=@$TEST_IMAGE" \
  -F "quality=75" \
  -F "maxWidth=1920" \
  -D headers.txt \
  -o compressed_resized.jpg
echo "Response Headers:"
cat headers.txt | grep -i "x-"
echo ""

echo "Tests completed!"
```

Make it executable and run:
```bash
chmod +x test.sh
./test.sh
```

## Performance Testing

Test with multiple concurrent requests:

```bash
# Test with 10 concurrent requests
for i in {1..10}; do
  curl -X POST http://localhost:3000/compress \
    -F "image=@test.jpg" \
    -F "quality=75" \
    -o "output_$i.jpg" &
done
wait
```

## Postman Testing Guide

### Setting Up the Request

1. **Create a new POST request** in Postman
2. **Set the URL:** `http://localhost:3000/compress`
3. **Set method to:** `POST`

### Configuring the Request Body

1. Go to the **Body** tab
2. Select **form-data**
3. Add the following fields:

| Key | Type | Value |
|-----|------|-------|
| `image` | File | Select your image file |
| `quality` | Text | `75` (optional, 1-100) |
| `maxWidth` | Text | `1920` (optional, 0 = no resize) |
| `maxHeight` | Text | `1080` (optional, 0 = no resize) |
| `format` | Text | `jpeg` or `png` (optional, default: jpeg) |

### Downloading the Compressed Image

There are **two methods** to download the compressed image in Postman:

#### Method 1: Using "Send and Download" (Recommended)

1. Click the **"Send and Download"** button (next to the Send button)
2. Postman will automatically save the response as a file
3. Choose where to save the file
4. The file will be named based on the `Content-Disposition` header (e.g., `compressed_yourfile.jpg`)

**Note:** The "Send and Download" button appears automatically when Postman detects a binary response (image, PDF, etc.)

#### Method 2: Manual Download from Response

1. Click **Send** (regular send button)
2. In the response section, you'll see the image preview
3. Click the **"Save Response"** button (three dots menu next to the response)
4. Select **"Save to a file"**
5. Choose the location and filename

#### Method 3: View Response as Image and Save

1. Click **Send**
2. In the response body, you should see the image preview
3. Right-click on the image preview
4. Select **"Save image as..."** (or similar option depending on your browser/Postman version)

### Viewing Response Headers

To see compression metadata:

1. After sending the request, go to the **Headers** tab in the response section
2. Look for these custom headers:
   - `X-Original-Size`: Original file size in bytes
   - `X-Compressed-Size`: Compressed file size in bytes
   - `X-Compression-Ratio`: Compression ratio as percentage
   - `X-Original-Format`: Original image format

### Example Postman Request Configuration

**URL:** `POST http://localhost:3000/compress`

**Body (form-data):**
```
image: [Select File] test.jpg
quality: 75
maxWidth: 1920
maxHeight: 1080
format: jpeg
```

**Expected Response:**
- Status: `200 OK`
- Content-Type: `image/jpeg` or `image/png`
- Body: Binary image data

### Troubleshooting

**If "Send and Download" button doesn't appear:**
- Make sure the response is actually binary (image data)
- Check that the server is returning the correct `Content-Type` header
- Try refreshing Postman or clearing cache

**If download doesn't work:**
- Check the response status code (should be 200)
- Verify the server is running
- Check the response body - if it's JSON, there might be an error message

**To verify the response is an image:**
- Look at the response headers - `Content-Type` should be `image/jpeg` or `image/png`
- The response body should show an image preview in Postman

## Notes

- Replace `test.jpg` with your actual test image file path
- The server runs on port 3000 by default (or set via `PORT` environment variable)
- Maximum file size is 50MB
- Supported input formats: JPEG, PNG, GIF, WebP
- Supported output formats: JPEG, PNG

