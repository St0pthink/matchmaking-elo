package pg

import "fmt"

func (storage *PGstorage) bucketFor(id uint64) int {
	return int(id % uint64(len(storage.buckets)))
}

func (storage *PGstorage) nextBucket() int {
	number := storage.created.Add(1)
	return int(number % uint64(len(storage.buckets)))
}

func schemaName(bucket int) string {
	return fmt.Sprintf("bucket_%d", bucket)
}

func tableIn(bucket int, table string) string {
	return schemaName(bucket) + "." + table
}
