package pg

import "fmt"

func (storage *PGstorage) bucketFor(matchID uint64) int {
	return int(matchID % uint64(len(storage.buckets)))
}

func schemaName(bucket int) string {
	return fmt.Sprintf("bucket_%d", bucket)
}

func tableIn(bucket int, table string) string {
	return schemaName(bucket) + "." + table
}
