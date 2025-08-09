package main

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"

	"musy/db"
	"musy/fft"
	"musy/hasher"

	"github.com/jonchammer/audio-io/wave"
)

const FileName = "../purify/songs/4.mp3"

func convertToProperFormat(fileName string, outputName string) error {
	cmd := exec.Command(
		"ffmpeg",
		"-y",
		"-i",
		fileName,
		"-ar",
		"44100",
		"-ac",
		"1",
		"-c:a",
		"pcm_f32le",
		fmt.Sprintf("%s.wav", outputName),
	)

	return cmd.Run()
}

func readProcessedFile(fileName string) ([]float32, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := wave.NewReader(file)
	header, err := reader.Header()
	if err != nil {
		fmt.Println("Error reading WAV header:", err)
	}
	data := make([]float32, header.SampleCount())
	_, err = reader.ReadFloat32(data)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func createHashForAll() {
	dbConn, err := db.NewHashDB()
	if err != nil {
		fmt.Printf("ERROR: Failed to initialize DB: %s\n", err)
	}

	for i := 1; i <= 10; i++ {
		fileName := fmt.Sprintf("../purify/songs/%d.mp3", i)
		convertToProperFormat(fileName, "output")
		data, err := readProcessedFile("output.wav")
		if err != nil {
			fmt.Printf("ERROR: %s\n", err)
			return
		}
		complexMatrix := fft.GetComplexMatrix(data)
		hashes := hasher.GetHashes(complexMatrix)
		fmt.Printf("INFO: Hash Calculated for SongID %d\n", i)
		dbConn.InsertHashes(hashes, i)
	}

	dbConn.Close()
}

func main() {
	querySong := "../../Downloads/WhatsApp Audio 2025-08-09 at 6.14.11 PM.aac"
	convertToProperFormat(querySong, "query")
	data, _ := readProcessedFile("./query.wav")
	matrix := fft.GetComplexMatrix(data)
	hashes := hasher.GetHashes(matrix)

	dbConn, _ := sql.Open("sqlite3", db.DatabaseFile)

	query := fmt.Sprintf("SELECT songId,COUNT(*) FROM hashes WHERE hash = %v OR hash = %v OR hash = %v OR hash = %v GROUP BY songId ORDER BY COUNT(*) DESC;\n", hashes[500], hashes[501], hashes[502], hashes[503])

	rows, err := dbConn.Query(query)
	if err != nil {
		fmt.Printf("ERROR: %s\n", err)
		return
	}

	defer rows.Close()

	// Iterate over the result set
	for rows.Next() {
		var id int
		var count int

		err = rows.Scan(&id, &count)
		if err != nil {
			panic(err)
		}

		// Print each row
		fmt.Printf("ID: %d, Count: %d\n", id, count)
	}

	// Check for errors encountered during iteration
	err = rows.Err()
	if err != nil {
		panic(err)
	}
}
