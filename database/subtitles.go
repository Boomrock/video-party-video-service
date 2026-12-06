package database

import "database/sql"

func (db *DB) createSubtitlesTable() error {
	_, err := db.conn.Exec(`
		CREATE TABLE IF NOT EXISTS video_subtitles (
			video_id INTEGER NOT NULL,
			language TEXT NOT NULL,
			contents BLOB NOT NULL,
			PRIMARY KEY (video_id, language)
		);
		CREATE TRIGGER IF NOT EXISTS delete_video_subtitles
		AFTER DELETE ON videos
		BEGIN
			DELETE FROM video_subtitles WHERE video_id = OLD.id;
		END;
	`)
	return err
}

func (db *DB) ListSubtitleLanguages(fileName string) ([]string, error) {
	rows, err := db.conn.Query(`
		SELECT s.language FROM video_subtitles s
		JOIN videos v ON v.id = s.video_id
		WHERE v.file_name = ? ORDER BY s.language
	`, fileName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	languages := []string{}
	for rows.Next() {
		var language string
		if err := rows.Scan(&language); err != nil {
			return nil, err
		}
		languages = append(languages, language)
	}
	return languages, rows.Err()
}

func (db *DB) GetSubtitle(fileName, language string) ([]byte, error) {
	var contents []byte
	err := db.conn.QueryRow(`
		SELECT s.contents FROM video_subtitles s
		JOIN videos v ON v.id = s.video_id
		WHERE v.file_name = ? AND s.language = ?
	`, fileName, language).Scan(&contents)
	return contents, err
}

func (db *DB) SaveSubtitle(fileName, language string, contents []byte) error {
	result, err := db.conn.Exec(`
		INSERT INTO video_subtitles (video_id, language, contents)
		SELECT id, ?, ? FROM videos WHERE file_name = ?
		ON CONFLICT(video_id, language) DO UPDATE SET contents = excluded.contents
	`, language, contents, fileName)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return sql.ErrNoRows
	}
	return err
}
