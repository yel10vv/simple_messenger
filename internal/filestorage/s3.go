package filestorage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

type S3Storage struct {
	client S3Client
	bucket *string
}

type S3Client interface {
	CreateBucket(ctx context.Context, params *s3.CreateBucketInput, optFns ...func(*s3.Options)) (*s3.CreateBucketOutput, error)
	PutObject(ctx context.Context, params *s3.PutObjectInput, optFns ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	HeadObject(context.Context, *s3.HeadObjectInput, ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error)
}

type S3Waiter interface {
	Wait(ctx context.Context, params *s3.HeadObjectInput, maxWaitDur time.Duration, optFns ...func(*s3.ObjectExistsWaiterOptions)) error
}

type ApiError interface {
	smithy.APIError
}

func (st *S3Storage) CreateBucket(ctx context.Context, bucket string) error {
	_, err := st.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		var owned *types.BucketAlreadyOwnedByYou
		var exists *types.BucketAlreadyExists
		if errors.As(err, &owned) {
			slog.DebugContext(ctx, fmt.Sprintf("You already own bucket %s.", bucket))
			//err = owned
		} else if errors.As(err, &exists) {
			slog.DebugContext(ctx, fmt.Sprintf("Bucket %s already exists.", bucket))
			//err = exists
		} else {
			return err
		}
	}
	return nil
}

var NewObjectExistsWaiter = func(client S3Client) S3Waiter {
	return s3.NewObjectExistsWaiter(client)
}

func NewS3Storage(client S3Client, bucket string) *S3Storage {
	return &S3Storage{
		client: client,
		bucket: aws.String(bucket),
	}
}

func (stor *S3Storage) GetObject(ctx context.Context, fileName string) ([]byte, error) {
	result, err := stor.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: stor.bucket,
		Key:    aws.String(fileName),
	})
	if err != nil {
		var noKey *types.NoSuchKey
		if errors.As(err, &noKey) {
			slog.Debug(fmt.Sprintf("Can't get object %s from bucket %s. No such key exists.\n", fileName, *stor.bucket))
			err = noKey
		} else {
			slog.Debug(fmt.Sprintf("Couldn't get object %v:%v. Here's why: %v\n", *stor.bucket, fileName, err))
		}
		return nil, err
	}
	defer func() {
		_ = result.Body.Close()
	}()
	ans, err := io.ReadAll(result.Body)
	if err != nil {
		return nil, err
	}
	return ans, nil
}

func (stor *S3Storage) PutObject(ctx context.Context, objectKey string, body io.Reader, id string) error {
	_, err := stor.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(*stor.bucket),
		Key:    aws.String(objectKey),
		Body:   body,
		Metadata: map[string]string{
			"idUser": id,
		},
	})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && apiErr.ErrorCode() == "EntityTooLarge" {
			slog.Debug(fmt.Sprintf("Error while uploading object to %s. The object is too large.\n"+
				"To upload objects larger than 5GB, use the S3 console (160GB max)\n"+
				"or the multipart upload API (5TB max).", *stor.bucket))
		} else {
			slog.Debug(fmt.Sprintf("Couldn't upload file %v to %v:%v. Here's why: %v\n",
				objectKey, *stor.bucket, objectKey, err))
		}
	} else {
		waiter := NewObjectExistsWaiter(stor.client)
		err = waiter.Wait(
			ctx, &s3.HeadObjectInput{Bucket: aws.String(*stor.bucket), Key: aws.String(objectKey)}, time.Minute)
		if err != nil {
			slog.Debug(fmt.Sprintf("Failed attempt to wait for object %s to exist.\n", objectKey))
		}
	}
	return err
}
