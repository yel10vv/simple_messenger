//go:build unit

package filestorage_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/mock"
	"gitlab.com/Linkimania/Me/internal/filestorage"
	filestorage_test "gitlab.com/Linkimania/Me/internal/mocks/filestorage"
)

func TestCreateBucket(t *testing.T) {
	bucket := "test"
	cases := []struct {
		name      string
		waitError error
		job       func(*filestorage_test.MockS3Client)
	}{
		{
			name:      "Error. BucketAlreadyOwnedByYou",
			waitError: nil,
			job: func(client *filestorage_test.MockS3Client) {
				client.On("CreateBucket", context.TODO(), &s3.CreateBucketInput{
					Bucket: aws.String(bucket),
				}).Return(nil, &types.BucketAlreadyOwnedByYou{})
			},
		},
		{
			name:      "Error. BucketAlreadyExists",
			waitError: nil,
			job: func(client *filestorage_test.MockS3Client) {
				client.On("CreateBucket", context.TODO(), &s3.CreateBucketInput{
					Bucket: aws.String(bucket),
				}).Return(nil, &types.BucketAlreadyExists{})
			},
		},
		{
			name:      "Error.",
			waitError: errors.New("needError"),
			job: func(client *filestorage_test.MockS3Client) {
				client.On("CreateBucket", context.TODO(), &s3.CreateBucketInput{
					Bucket: aws.String(bucket),
				}).Return(nil, errors.New("needError"))
			},
		},
		{
			name:      "Good.",
			waitError: nil,
			job: func(client *filestorage_test.MockS3Client) {
				client.On("CreateBucket", context.TODO(), &s3.CreateBucketInput{
					Bucket: aws.String(bucket),
				}).Return(nil, nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			ctx := context.TODO()
			s3Client := filestorage_test.NewMockS3Client(t)
			c.job(s3Client)
			s3stor := filestorage.NewS3Storage(s3Client, bucket)
			err := s3stor.CreateBucket(ctx, bucket)
			if !errors.Is(c.waitError, err) {
				if c.waitError.Error() != err.Error() {
					t.Fatalf("Want: %v\nGot: %v", c.waitError, err)
				}
			}
		})
		if !ok {
			break
		}
	}
}

func TestGetObjectS3(t *testing.T) {
	bucket := "test"
	fileName := "fileName"
	cases := []struct {
		name      string
		waitError error
		job       func(*filestorage_test.MockS3Client)
	}{
		{
			name:      "Error. NoSuchKey",
			waitError: &types.NoSuchKey{},
			job: func(client *filestorage_test.MockS3Client) {
				client.On("GetObject", context.TODO(), &s3.GetObjectInput{
					Bucket: aws.String(bucket),
					Key:    aws.String(fileName),
				}).Return(nil, &types.NoSuchKey{})
			},
		},
		{
			name:      "Error. another error Get object",
			waitError: errors.New("error"),
			job: func(client *filestorage_test.MockS3Client) {
				client.On("GetObject", context.TODO(), &s3.GetObjectInput{
					Bucket: aws.String(bucket),
					Key:    aws.String(fileName),
				}).Return(nil, errors.New("error"))
			},
		},
		{
			name:      "Good.",
			waitError: nil,
			job: func(client *filestorage_test.MockS3Client) {
				bodyContent := "Это тестовое содержимое файла"
				bodyReader := io.NopCloser(bytes.NewReader([]byte(bodyContent)))
				client.On("GetObject", context.TODO(), &s3.GetObjectInput{
					Bucket: aws.String(bucket),
					Key:    aws.String(fileName),
				}).Return(&s3.GetObjectOutput{
					Body: bodyReader,
				}, nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			ctx := context.TODO()
			s3Client := filestorage_test.NewMockS3Client(t)
			c.job(s3Client)
			s3stor := filestorage.NewS3Storage(s3Client, bucket)
			_, err := s3stor.GetObject(ctx, fileName)
			if !errors.Is(c.waitError, err) {
				if err == nil || c.waitError == nil || c.waitError.Error() != err.Error() {
					t.Fatalf("Want: %v\nGot: %v", c.waitError, err)
				}
				return
			}
		})
		if !ok {
			break
		}
	}
}

func TestPutObject(t *testing.T) {
	bucket := "test"
	objectKey := "avatar"
	body := []byte{
		23, 45, 45,
	}
	originalObjectExistsWaiter := filestorage.NewObjectExistsWaiter
	defer func() { filestorage.NewObjectExistsWaiter = originalObjectExistsWaiter }()
	cases := []struct {
		name      string
		isError   bool
		objectKey string
		body      []byte
		job       func(*filestorage_test.MockS3Client, *filestorage_test.MockS3Waiter)
	}{
		{
			name:      "Error. PutObject APIError",
			isError:   true,
			objectKey: objectKey,
			body:      body,
			job: func(client *filestorage_test.MockS3Client, waiter *filestorage_test.MockS3Waiter) {
				mockError := filestorage_test.NewMockApiError(t)
				mockError.On("ErrorCode").Return("EntityTooLarge")
				client.On("PutObject", context.TODO(), mock.AnythingOfType("*s3.PutObjectInput")).
					Return(nil, mockError)
			},
		},
		{
			name:      "Error. PutObject",
			isError:   true,
			objectKey: objectKey,
			body:      body,
			job: func(client *filestorage_test.MockS3Client, waiter *filestorage_test.MockS3Waiter) {
				client.On("PutObject", context.TODO(), mock.AnythingOfType("*s3.PutObjectInput")).
					Return(nil, errors.New("df"))
			},
		},
		{
			name:      "Error. Wait.",
			isError:   true,
			objectKey: objectKey,
			body:      body,
			job: func(client *filestorage_test.MockS3Client, waiter *filestorage_test.MockS3Waiter) {
				client.On("PutObject", context.TODO(), mock.AnythingOfType("*s3.PutObjectInput")).
					Return(nil, nil)
				waiter.On("Wait", context.TODO(), mock.AnythingOfType("*s3.HeadObjectInput"), time.Minute).Return(errors.New("error"))
			},
		},
		{
			name:      "Good",
			isError:   false,
			objectKey: objectKey,
			body:      body,
			job: func(client *filestorage_test.MockS3Client, waiter *filestorage_test.MockS3Waiter) {
				client.On("PutObject", context.TODO(), mock.AnythingOfType("*s3.PutObjectInput")).
					Return(nil, nil)
				waiter.On("Wait", context.TODO(), mock.AnythingOfType("*s3.HeadObjectInput"), time.Minute).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			ctx := context.TODO()
			s3Client := filestorage_test.NewMockS3Client(t)
			s3Waiter := filestorage_test.NewMockS3Waiter(t)
			if c.job != nil {
				c.job(s3Client, s3Waiter)
			}
			filestorage.NewObjectExistsWaiter = func(client filestorage.S3Client) filestorage.S3Waiter {
				return s3Waiter
			}
			s3stor := filestorage.NewS3Storage(s3Client, bucket)
			err := s3stor.PutObject(ctx, c.objectKey, bytes.NewReader(c.body), "0")
			if c.isError {
				if err == nil {
					t.Fatal("Need error")
				}
				return
			}
			if err != nil {
				t.Fatal("exist error", err)
			}
		})
		if !ok {
			break
		}
	}
}
