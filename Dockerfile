# Use AWS Lambda base image for Go
FROM public.ecr.aws/lambda/go:1

# Install FFmpeg
RUN yum install -y ffmpeg

# Copy Go source
COPY main.go .

# Build binary
RUN go build -o main main.go

# Set Lambda handler
CMD ["main"]