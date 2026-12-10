package services

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"net/url"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	xdraw "golang.org/x/image/draw"
)

type Pictures struct {
	endpoint, bucket, accessKey, secretKey, region string
}

func NewPictures(endpoint, bucket, accessKey, secretKey, region string) *Pictures {
	return &Pictures{
		endpoint: strings.TrimRight(endpoint, "/"), bucket: bucket,
		accessKey: accessKey, secretKey: secretKey, region: region,
	}
}

func (p *Pictures) Store(ctx context.Context, key string, picture []byte) error {
	if p.endpoint == "" || p.bucket == "" || p.accessKey == "" || p.secretKey == "" {
		return fmt.Errorf("picture storage is not configured")
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(p.region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(p.accessKey, p.secretKey, "")),
	)
	if err != nil {
		return fmt.Errorf("load object storage configuration: %w", err)
	}
	client := s3.NewFromConfig(cfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(p.endpoint)
		options.UsePathStyle = true
	})
	if _, err := client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(p.bucket), Key: aws.String(key), Body: bytes.NewReader(picture),
		ContentType: aws.String("image/jpeg"), CacheControl: aws.String("public, max-age=31536000, immutable"),
	}); err != nil {
		return fmt.Errorf("upload profile picture: %w", err)
	}
	return nil
}

func (p *Pictures) PublicURL(attribute string) string {
	path, version, hasVersion := strings.Cut(attribute, "?")
	u := p.endpoint + "/" + url.PathEscape(p.bucket) + "/" + path
	if hasVersion {
		u += "?" + version
	}
	return u
}

func ResizeJPEG(source []byte) ([]byte, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(source))
	if err != nil {
		return nil, fmt.Errorf("decode profile picture: %w", err)
	}
	if config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 24_000_000 {
		return nil, fmt.Errorf("profile picture dimensions are too large")
	}
	decoded, _, err := image.Decode(bytes.NewReader(source))
	if err != nil {
		return nil, fmt.Errorf("decode profile picture: %w", err)
	}
	bounds := decoded.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	side := min(width, height)
	left, top := bounds.Min.X+(width-side)/2, bounds.Min.Y+(height-side)/2
	resized := image.NewRGBA(image.Rect(0, 0, 256, 256))
	sourceBounds := image.Rect(left, top, left+side, top+side)
	xdraw.CatmullRom.Scale(resized, resized.Bounds(), decoded, sourceBounds, xdraw.Src, nil)

	var output bytes.Buffer
	if err := jpeg.Encode(&output, resized, &jpeg.Options{Quality: 88}); err != nil {
		return nil, fmt.Errorf("encode profile picture: %w", err)
	}
	return output.Bytes(), nil
}
