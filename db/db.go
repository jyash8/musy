package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

const DatabaseFile = "./music-hash.db"

type HashDB struct {
	db *sql.DB
}

const CreateQuery string = `
  CREATE TABLE IF NOT EXISTS hashes (
  songID INTEGER NOT NULL,
  time INTEGER NOT NULL,
  hash INTEGER NOT NULL,
  PRIMARY KEY (songID, time)
  );`

func NewHashDB() (*HashDB, error) {
	db, err := sql.Open("sqlite3", DatabaseFile)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(CreateQuery); err != nil {
		return nil, err
	}
	return &HashDB{
		db: db,
	}, nil
}

func (c *HashDB) Insert(hashEntry HashEntry) (int, error) {
	res, err := c.db.Exec(
		"INSERT INTO hashes VALUES(?, ?, ?);",
		hashEntry.SongID,
		hashEntry.Time,
		hashEntry.Hash,
	)
	if err != nil {
		return 0, err
	}

	var id int64
	if id, err = res.LastInsertId(); err != nil {
		return 0, err
	}

	return int(id), nil
}

func (c *HashDB) InsertHashes(hashes []int64, songID int) error {
	for i, hash := range hashes {
		if hash != 0 {
			_, err := c.Insert(HashEntry{
				SongID: songID,
				Time:   i,
				Hash:   hash,
			})
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (c *HashDB) Close() error {
	return c.db.Close()
}

type HashEntry struct {
	SongID int
	Hash   int64
	Time   int
}

type DataPoint struct {
	time   int
	songID int
}

func DataPointNew(songID int, time int) DataPoint {
	return DataPoint{
		songID: songID,
		time:   time,
	}
}

func (point *DataPoint) GetTime() int {
	return point.time
}

func (point *DataPoint) GetSongID() int {
	return point.songID
}
