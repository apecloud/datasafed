package kopia

import (
	"github.com/kopia/kopia/snapshot/upload"

	"github.com/apecloud/datasafed/pkg/logging"
)

// LoggingUploadProgress is an implementation of upload.Progress.
type LoggingUploadProgress struct {
	logger logging.Logger
}

func (p *LoggingUploadProgress) Enabled() bool { return true }

func (p *LoggingUploadProgress) EstimationParameters() upload.EstimationParameters {
	return upload.EstimationParameters{Type: upload.EstimationTypeClassic}
}

// UploadStarted implements upload.Progress.
func (p *LoggingUploadProgress) UploadStarted() {
	p.logger.Infof("[PROGRESS] Upload started")
}

// EstimatedDataSize implements upload.Progress.
func (p *LoggingUploadProgress) EstimatedDataSize(fileCount, totalBytes int64) {
	p.logger.Infof("[PROGRESS] Estimated data size: %d files, %d bytes", fileCount, totalBytes)
}

// UploadFinished implements upload.Progress.
func (p *LoggingUploadProgress) UploadFinished() {
	p.logger.Infof("[PROGRESS] Upload finished")
}

// HashedBytes implements upload.Progress.
func (p *LoggingUploadProgress) HashedBytes(numBytes int64) {
	p.logger.Infof("[PROGRESS] Hashed %d bytes", numBytes)
}

// ExcludedFile implements upload.Progress.
func (p *LoggingUploadProgress) ExcludedFile(fname string, numBytes int64) {
	p.logger.Infof("[PROGRESS] Excluded %s (%d bytes)", fname, numBytes)
}

// ExcludedDir implements upload.Progress.
func (p *LoggingUploadProgress) ExcludedDir(dirname string) {
	p.logger.Infof("[PROGRESS] Excluded %s", dirname)
}

// CachedFile implements upload.Progress.
func (p *LoggingUploadProgress) CachedFile(fname string, numBytes int64) {
	p.logger.Infof("[PROGRESS] Cached %s (%d bytes)", fname, numBytes)
}

// UploadedBytes implements upload.Progress.
func (p *LoggingUploadProgress) UploadedBytes(numBytes int64) {
	p.logger.Infof("[PROGRESS] Uploaded %d bytes", numBytes)
}

// HashingFile implements upload.Progress.
func (p *LoggingUploadProgress) HashingFile(fname string) {
	p.logger.Infof("[PROGRESS] Hashing %s", fname)
}

// FinishedHashingFile implements upload.Progress.
func (p *LoggingUploadProgress) FinishedHashingFile(fname string, numBytes int64) {
	p.logger.Infof("[PROGRESS] Finished hashing %s (%d bytes)", fname, numBytes)
}

// FinishedFile implements upload.Progress.
func (p *LoggingUploadProgress) FinishedFile(fname string, err error) {
	p.logger.Infof("[PROGRESS] Finished %s (%v)", fname, err)
}

// StartedDirectory implements upload.Progress.
func (p *LoggingUploadProgress) StartedDirectory(dirname string) {
	p.logger.Infof("[PROGRESS] Started %s", dirname)
}

// FinishedDirectory implements upload.Progress.
func (p *LoggingUploadProgress) FinishedDirectory(dirname string) {
	p.logger.Infof("[PROGRESS] Finished %s", dirname)
}

// Error implements upload.Progress.
func (p *LoggingUploadProgress) Error(path string, err error, isIgnored bool) {
	p.logger.Infof("[PROGRESS] Error %s (%v, ignored=%v)", path, err, isIgnored)
}

var _ upload.Progress = (*LoggingUploadProgress)(nil)

func newLoggingUploadProgress(logger logging.Logger) *LoggingUploadProgress {
	return &LoggingUploadProgress{logger: logger}
}
