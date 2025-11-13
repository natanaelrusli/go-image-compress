# Go Image Compressor

A high-performance HTTP server for image compression built with Go and Fiber.

## Features

- 🚀 Fast image compression using Go's native image processing
- 📦 Support for JPEG, PNG, and WebP formats
- 🔧 Configurable compression quality and dimensions
- 📏 Automatic image resizing
- 🌐 RESTful API with CORS support
- 📊 Compression ratio reporting

## Installation

```bash
go mod download
```

## Usage

### Development (with live reload)

Install Air for live reloading during development:

```bash
go install github.com/air-verse/air@latest
```

Run the server with Air:

```bash
air
```

Air will automatically rebuild and restart the server when you make code changes.

### Production

Start the server directly:

```bash
go run main.go
```

Or build and run:

```bash
go build -o server .
./server
```

The server will start on port 3000 (or the PORT environment variable).

### API Endpoints

#### POST /compress

Compress and optionally resize an image.

**Form Data Parameters:**
- `image` (required): The image file to compress
- `quality` (optional): JPEG quality (1-100, default: 85)
- `maxWidth` (optional): Maximum width in pixels (0 = no resize, default: 0)
- `maxHeight` (optional): Maximum height in pixels (0 = no resize, default: 0)
- `format` (optional): Output format - `jpeg` or `png` (default: jpeg)

**Example using curl:**

```bash
# Basic compression
curl -X POST http://localhost:3000/compress \
  -F "image=@photo.jpg" \
  -o compressed.jpg

# With custom quality and resize
curl -X POST http://localhost:3000/compress \
  -F "image=@photo.jpg" \
  -F "quality=75" \
  -F "maxWidth=1920" \
  -F "maxHeight=1080" \
  -F "format=jpeg" \
  -o compressed.jpg

# Convert to PNG
curl -X POST http://localhost:3000/compress \
  -F "image=@photo.jpg" \
  -F "format=png" \
  -o compressed.png
```

**Response Headers:**
- `X-Original-Size`: Original file size in bytes
- `X-Compressed-Size`: Compressed file size in bytes
- `X-Compression-Ratio`: Compression ratio as percentage
- `X-Original-Format`: Original image format

#### GET /health

Health check endpoint.

```bash
curl http://localhost:3000/health
```

## Environment Variables

- `PORT`: Server port (default: 3000)

## Supported Image Formats

**Input:** JPEG, PNG, GIF, WebP
**Output:** JPEG, PNG

## License

MIT

