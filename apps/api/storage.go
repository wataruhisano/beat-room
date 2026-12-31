package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// s3Config は倉庫への接続設定。値はすべて環境変数から読む
type s3Config struct {
	Endpoint        string // 例: http://127.0.0.1:8333、https://<account>.r2.cloudflarestorage.com
	Region          string // R2は "auto"
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	UsePathStyle    bool // SeaweedFSは true（http://host/bucket/key の形で呼ぶ）
}

// s3ConfigFromEnv は prefix 付きの環境変数から設定を読む。
// 例: prefix "S3_" なら S3_ENDPOINT、S3_BUCKET …
func s3ConfigFromEnv(prefix string) (s3Config, error) {
	cfg := s3Config{
		Endpoint:        os.Getenv(prefix + "ENDPOINT"),
		Region:          os.Getenv(prefix + "REGION"),
		Bucket:          os.Getenv(prefix + "BUCKET"),
		AccessKeyID:     os.Getenv(prefix + "ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv(prefix + "SECRET_ACCESS_KEY"),
	}
	if cfg.Region == "" {
		cfg.Region = "auto"
	}
	if v := os.Getenv(prefix + "USE_PATH_STYLE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return s3Config{}, fmt.Errorf("%sUSE_PATH_STYLE: %w", prefix, err)
		}
		cfg.UsePathStyle = b
	}
	for name, v := range map[string]string{
		"ENDPOINT":          cfg.Endpoint,
		"BUCKET":            cfg.Bucket,
		"ACCESS_KEY_ID":     cfg.AccessKeyID,
		"SECRET_ACCESS_KEY": cfg.SecretAccessKey,
	} {
		if v == "" {
			return s3Config{}, fmt.Errorf("%s%s is required", prefix, name)
		}
	}
	return cfg, nil
}

// objectStore は倉庫の操作。handlerは s3Store を直接ではなく、これを通して使う。
// testでは、保存に失敗する偽物などに差し替えられる
type objectStore interface {
	put(ctx context.Context, key string, data []byte, contentType string) error
	get(ctx context.Context, key string) ([]byte, error)
	delete(ctx context.Context, key string) error
}

// s3Store はMP3の中身をしまう倉庫（object storage）を操作する。
// 本番はCloudflare R2、localとCIはSeaweedFS。どちらもS3 APIで話す（ADR 0003、0012、0017）
type s3Store struct {
	client *s3.Client
	bucket string
}

// newS3Store は倉庫のclientを作る。
// AWSの設定file（~/.aws）や他の環境変数は読まず、cfgの値だけを使う
func newS3Store(cfg s3Config) *s3Store {
	client := s3.New(s3.Options{
		Region:       cfg.Region,
		BaseEndpoint: aws.String(cfg.Endpoint),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		UsePathStyle: cfg.UsePathStyle,
		// S3以外の互換storageで失敗しないよう、checksumは必要なときだけ付ける（ADR 0017）
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	return &s3Store{client: client, bucket: cfg.Bucket}
}

func (s *s3Store) put(ctx context.Context, key string, data []byte, contentType string) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("put object %s: %w", key, err)
	}
	return nil
}

func (s *s3Store) get(ctx context.Context, key string) ([]byte, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var noKey *types.NoSuchKey
		if errors.As(err, &noKey) {
			return nil, errNotFound
		}
		return nil, fmt.Errorf("get object %s: %w", key, err)
	}
	defer func() { _ = out.Body.Close() }()
	return io.ReadAll(out.Body)
}

func (s *s3Store) delete(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete object %s: %w", key, err)
	}
	return nil
}

// ensureBucket はbucketがなければ作る。localとtestの準備用で、本番では使わない
func (s *s3Store) ensureBucket(ctx context.Context) error {
	_, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(s.bucket)})
	var owned *types.BucketAlreadyOwnedByYou
	var exists *types.BucketAlreadyExists
	if err == nil || errors.As(err, &owned) || errors.As(err, &exists) {
		return nil
	}
	return fmt.Errorf("create bucket %s: %w", s.bucket, err)
}
