package main

import (
	"fmt"
)

// An interface is a contract written by the caller describing the minimum behavior it needs;
// any type that happens to have those methods satisfies it automatically,
// which lets you swap implementations — for testing, for multiple backends, or to avoid coupling — without changing the caller.

// 1. THE INTERFACE (The Job Description)
// An interface is a contract. It says what something must be able to do, without saying how it does it.
// "I don't care how you do it, but you must be able to Save and Get files."
type FileStorage interface {
	Save(filename string, data []byte) error
	Get(filename string) ([]byte, error)
}

// 2. IMPLEMENTATION A: Local Storage
type LocalStorage struct {
	Directory string
}

func (l *LocalStorage) Save(filename string, data []byte) error {
	fmt.Printf("Saving %s to local folder %s\n", filename, l.Directory)
	// In reality: os.WriteFile(filepath.Join(l.Directory, filename), data, 0644)
	return nil
}

func (l *LocalStorage) Get(filename string) ([]byte, error) {
	fmt.Printf("Getting %s from local folder %s\n", filename, l.Directory)
	return []byte("fake local data"), nil
}

// 3. IMPLEMENTATION B: Cloud Storage (AWS S3)
type CloudStorage struct {
	BucketName string
}

func (c *CloudStorage) Save(filename string, data []byte) error {
	fmt.Printf("Uploading %s to AWS S3 bucket %s\n", filename, c.BucketName)
	// In reality: aws-sdk-go code to upload to S3
	return nil
}

func (c *CloudStorage) Get(filename string) ([]byte, error) {
	fmt.Printf("Downloading %s from AWS S3 bucket %s\n", filename, c.BucketName)
	return []byte("fake cloud data"), nil
}

// 4. THE BUSINESS LOGIC (Where the magic happens)
// Notice this function doesn't know about Local or Cloud.
// It only knows about the FileStorage contract!
func UploadUserProfilePicture(storage FileStorage, userID string, pictureData []byte) error {
	filename := userID + "_avatar.png"

	// We just call Save. We don't care if it's local or cloud!
	err := storage.Save(filename, pictureData)
	if err != nil {
		return fmt.Errorf("failed to upload picture: %w", err)
	}

	fmt.Println("Success! Picture uploaded.")
	return nil
}

func main() {
	pictureData := []byte("fake image bytes")

	// Scenario 1: Client wants Local Storage
	localStore := &LocalStorage{Directory: "./uploads"}
	UploadUserProfilePicture(localStore, "user123", pictureData)

	fmt.Println("---")

	// Scenario 2: Client changes mind and wants AWS S3
	// WE DON'T CHANGE A SINGLE LINE OF UploadUserProfilePicture!
	cloudStore := &CloudStorage{BucketName: "my-client-bucket"}
	UploadUserProfilePicture(cloudStore, "user123", pictureData)

	// using simple_interface example
	speak(Dog{})
	speak(Cat{})
}
