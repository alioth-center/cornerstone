package storage

import (
	"bytes"
	"context"
	"errors"
	"strings"

	srvlog "github.com/alioth-center/cornerstone/logger/service"
	"github.com/alioth-center/cornerstone/requester"
	"github.com/alioth-center/cornerstone/trace"
	"github.com/alioth-center/cornerstone/utils/values"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type s3Storage struct {
	client *s3.Client
	logger srvlog.ServiceLogger
	bucket string
}

type S3Config struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	Region          string
	Bucket          string
}

func (s *s3Storage) ReadFile(ctx context.Context, path string) (content *bytes.Buffer, err error) {
	if exist, checkErr := s.Exists(ctx, path); checkErr != nil {
		s.logger.Error(srvlog.NewField(ctx).ErrorWithCause(checkErr, CauseReasonS3Storage, "failed to check read file existence"))

		return nil, checkErr
	} else if !exist {
		s.logger.Info(srvlog.NewField(ctx).Messagef("file does not exist").Data(path))

		return nil, ErrStorageResourceNotExist
	}

	output, getErr := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(path),
	})
	if getErr != nil {
		s.logger.Error(srvlog.NewField(ctx).ErrorWithCause(getErr, CauseReasonS3Storage, "failed to get s3 object"))

		return nil, ErrStorageReadFailed
	}
	defer values.IgnoreErrorFunc(output.Body.Close)

	buffer := &bytes.Buffer{}
	if _, readErr := buffer.ReadFrom(output.Body); readErr != nil {
		s.logger.Error(srvlog.NewField(ctx).ErrorWithCause(readErr, CauseReasonS3Storage, "failed to read s3 object"))

		return nil, ErrStorageReadFailed
	}

	return buffer, nil
}

func (s *s3Storage) WriteFile(ctx context.Context, path string, content *bytes.Buffer) (err error) {
	_, writeErr := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(path),
		Body:   content,
	})
	if writeErr != nil {
		s.logger.Error(srvlog.NewField(ctx).ErrorWithCause(writeErr, CauseReasonS3Storage, "failed to write s3 object"))

		return ErrStorageWriteFailed
	}

	return nil
}

func (s *s3Storage) Exists(ctx context.Context, path string) (exist bool, err error) {
	_, checkErr := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(path),
	})
	if checkErr != nil {
		var notFound *types.NotFound
		if strings.Contains(checkErr.Error(), "NotFound") || strings.Contains(checkErr.Error(), "404") || strings.Contains(checkErr.Error(), "NoSuchKey") || errors.As(checkErr, &notFound) {
			return false, nil
		}
		s.logger.Error(srvlog.NewField(ctx).ErrorWithCause(checkErr, CauseReasonS3Storage, "failed to check existence of s3 object"))

		return false, ErrStorageReadFailed
	}

	return true, nil
}

func (s *s3Storage) ListFiles(ctx context.Context, prefix string) (files []string, err error) {
	output, listErr := s.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: aws.String(s.bucket),
		Prefix: aws.String(prefix),
	})
	if listErr != nil {
		var notFound *types.NoSuchBucket
		if strings.Contains(listErr.Error(), "NoSuchBucket") || errors.As(listErr, &notFound) {
			s.logger.Info(srvlog.NewField(ctx).Messagef("bucket does not exist").Data(prefix))

			return nil, ErrStorageResourceNotExist
		}
		s.logger.Error(srvlog.NewField(ctx).ErrorWithCause(listErr, CauseReasonS3Storage, "failed to list s3 objects"))

		return nil, ErrStorageReadFailed
	}

	files = make([]string, 0, len(output.Contents))
	for _, obj := range output.Contents {
		if obj.Key != nil {
			files = append(files, *obj.Key)
		}
	}

	return files, nil
}

func NewS3Storage(option *S3Config, logger srvlog.ServiceLogger, requester requester.Client) (storage Storage, err error) {
	conf, loadConfigErr := config.LoadDefaultConfig(
		trace.DefaultTracer().Background(),
		config.WithRegion(option.Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			option.AccessKeyID,
			option.SecretAccessKey,
			"",
		)),
	)
	if loadConfigErr != nil {
		return nil, loadConfigErr
	}

	s := &s3Storage{logger: logger}
	s.client = s3.NewFromConfig(conf, func(o *s3.Options) {
		o.HTTPClient = requester.RawClient()
		if option.Endpoint != "" {
			o.BaseEndpoint = aws.String(option.Endpoint)
			o.UsePathStyle = true
		}
	})
	s.bucket = option.Bucket

	return s, nil
}
