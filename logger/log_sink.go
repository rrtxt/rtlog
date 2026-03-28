package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/elastic/go-elasticsearch/v9"
)

type LogSink interface {
	Write(entry LogEntry) error
	WriteBatch(entries []LogEntry) error
}

// FileSink : Write log to file
type FileSink struct {
	file *os.File
}

func NewFileSink(path string) (*FileSink, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}

	return &FileSink{file: f}, nil
}

func (f *FileSink) Write(entry LogEntry) error {
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	_, err = f.file.Write(append(data, '\n'))
	return err
}

func (f *FileSink) WriteBatch(entries []LogEntry) error {
	for _, entry := range entries {
		err := f.Write(entry)
		if err != nil {
			return err
		}
	}

	return nil
}

// ElasticSink : Write log to elasticsearch instance
type ElasticSink struct {
	client    *elasticsearch.Client
	indexName string
}

func NewElasticSink(client *elasticsearch.Client, indexName string) (*ElasticSink, error) {
	elasticSink := ElasticSink{
		client:    client,
		indexName: indexName,
	}

	err := elasticSink.ensureIndex()
	if err != nil {
		return nil, err
	}

	return &elasticSink, err
}

func (e *ElasticSink) ensureIndex() error {
	res, err := e.client.Indices.Exists([]string{e.indexName})
	if err != nil {
		return err
	}

	defer res.Body.Close()

	if res.StatusCode == 404 {
		_, err = e.client.Indices.Create(e.indexName)
		return err
	}

	return nil
}

func (e *ElasticSink) Write(entry LogEntry) error {
	return e.WriteBatch([]LogEntry{entry})
}

func (e *ElasticSink) WriteBatch(entries []LogEntry) error {
	var buf bytes.Buffer

	for _, entry := range entries {
		meta := map[string]interface{}{
			"index": map[string]interface{}{
				"_index": e.indexName,
			},
		}

		metadata, err := json.Marshal(meta)
		if err != nil {
			return err
		}

		data, err := json.Marshal(entry)
		if err != nil {
			return err
		}

		buf.Write(metadata)
		buf.WriteByte('\n')
		buf.Write(data)
		buf.WriteByte('\n')
	}

	res, err := e.client.Bulk(&buf)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk insert failed")
	}

	return nil
}
