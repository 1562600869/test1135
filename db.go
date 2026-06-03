package main

import (
	"database/sql"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

var (
	db   *sql.DB
	once sync.Once
)

func InitDB(path string) error {
	var err error
	db, err = sql.Open("sqlite3", path+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return err
	}
	if err = db.Ping(); err != nil {
		return err
	}
	return createTables()
}

func createTables() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nickname TEXT NOT NULL,
			grade TEXT NOT NULL CHECK(grade IN ('初一','初二','初三')),
			class TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS exhibitions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			exhibition_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			github_link TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(student_id) REFERENCES students(id),
			FOREIGN KEY(exhibition_id) REFERENCES exhibitions(id),
			UNIQUE(student_id, exhibition_id)
		)`,
		`CREATE TABLE IF NOT EXISTS reviews (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			reviewer_id INTEGER NOT NULL,
			project_id INTEGER NOT NULL,
			creativity INTEGER NOT NULL CHECK(creativity BETWEEN 1 AND 5),
			technical INTEGER NOT NULL CHECK(technical BETWEEN 1 AND 5),
			completeness INTEGER NOT NULL CHECK(completeness BETWEEN 1 AND 5),
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(reviewer_id) REFERENCES students(id),
			FOREIGN KEY(project_id) REFERENCES projects(id),
			UNIQUE(reviewer_id, project_id)
		)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

type Student struct {
	ID        int64  `json:"id"`
	Nickname  string `json:"nickname"`
	Grade     string `json:"grade"`
	Class     string `json:"class"`
	CreatedAt string `json:"created_at"`
}

func CreateStudent(nickname, grade, class string) (*Student, error) {
	res, err := db.Exec("INSERT INTO students(nickname,grade,class) VALUES(?,?,?)", nickname, grade, class)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Student{ID: id, Nickname: nickname, Grade: grade, Class: class}, nil
}

func ListStudents() ([]Student, error) {
	rows, err := db.Query("SELECT id,nickname,grade,class,created_at FROM students ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Nickname, &s.Grade, &s.Class, &s.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, nil
}

type Exhibition struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

func CreateExhibition(name string) (*Exhibition, error) {
	res, err := db.Exec("INSERT INTO exhibitions(name) VALUES(?)", name)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Exhibition{ID: id, Name: name}, nil
}

func ListExhibitions() ([]Exhibition, error) {
	rows, err := db.Query("SELECT id,name,created_at FROM exhibitions ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Exhibition
	for rows.Next() {
		var e Exhibition
		if err := rows.Scan(&e.ID, &e.Name, &e.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, nil
}

func GetLatestExhibition() (*Exhibition, error) {
	var e Exhibition
	err := db.QueryRow("SELECT id,name,created_at FROM exhibitions ORDER BY id DESC LIMIT 1").Scan(&e.ID, &e.Name, &e.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

type Project struct {
	ID            int64   `json:"id"`
	StudentID     int64   `json:"student_id"`
	ExhibitionID  int64   `json:"exhibition_id"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	GithubLink    string  `json:"github_link"`
	CreatedAt     string  `json:"created_at"`
	StudentName   string  `json:"student_name,omitempty"`
	StudentGrade  string  `json:"student_grade,omitempty"`
	AvgCreativity float64 `json:"avg_creativity,omitempty"`
	AvgTechnical  float64 `json:"avg_technical,omitempty"`
	AvgComplete   float64 `json:"avg_completeness,omitempty"`
	AvgScore      float64 `json:"avg_score,omitempty"`
	ReviewCount   int     `json:"review_count,omitempty"`
}

func CreateProject(studentID, exhibitionID int64, name, description, githubLink string) (*Project, error) {
	res, err := db.Exec("INSERT INTO projects(student_id,exhibition_id,name,description,github_link) VALUES(?,?,?,?,?)",
		studentID, exhibitionID, name, description, githubLink)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Project{ID: id, StudentID: studentID, ExhibitionID: exhibitionID, Name: name, Description: description, GithubLink: githubLink}, nil
}

func ListProjectsByExhibition(exhibitionID int64) ([]Project, error) {
	rows, err := db.Query(`
		SELECT p.id, p.student_id, p.exhibition_id, p.name, p.description, p.github_link, p.created_at,
			s.nickname, s.grade,
			COALESCE(AVG(r.creativity),0), COALESCE(AVG(r.technical),0), COALESCE(AVG(r.completeness),0),
			COALESCE((AVG(r.creativity)+AVG(r.technical)+AVG(r.completeness))/3.0,0),
			COUNT(r.id)
		FROM projects p
		JOIN students s ON p.student_id = s.id
		LEFT JOIN reviews r ON p.id = r.project_id
		WHERE p.exhibition_id = ?
		GROUP BY p.id
		ORDER BY p.id`, exhibitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.StudentID, &p.ExhibitionID, &p.Name, &p.Description, &p.GithubLink, &p.CreatedAt,
			&p.StudentName, &p.StudentGrade,
			&p.AvgCreativity, &p.AvgTechnical, &p.AvgComplete, &p.AvgScore, &p.ReviewCount); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func GetProjectByID(id int64) (*Project, error) {
	var p Project
	err := db.QueryRow(`SELECT id,student_id,exhibition_id,name,description,github_link,created_at FROM projects WHERE id=?`, id).
		Scan(&p.ID, &p.StudentID, &p.ExhibitionID, &p.Name, &p.Description, &p.GithubLink, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

type Review struct {
	ID           int64  `json:"id"`
	ReviewerID   int64  `json:"reviewer_id"`
	ProjectID    int64  `json:"project_id"`
	Creativity   int    `json:"creativity"`
	Technical    int    `json:"technical"`
	Completeness int    `json:"completeness"`
	CreatedAt    string `json:"created_at"`
}

func CreateReview(reviewerID, projectID int64, creativity, technical, completeness int) (*Review, error) {
	res, err := db.Exec("INSERT INTO reviews(reviewer_id,project_id,creativity,technical,completeness) VALUES(?,?,?,?,?)",
		reviewerID, projectID, creativity, technical, completeness)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &Review{ID: id, ReviewerID: reviewerID, ProjectID: projectID, Creativity: creativity, Technical: technical, Completeness: completeness}, nil
}

func HasReviewed(reviewerID, projectID int64) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM reviews WHERE reviewer_id=? AND project_id=?", reviewerID, projectID).Scan(&count)
	return count > 0, err
}

type GradeStat struct {
	Grade string `json:"grade"`
	Count int    `json:"count"`
}

func GetGradeStats(exhibitionID int64) ([]GradeStat, error) {
	rows, err := db.Query(`
		SELECT s.grade, COUNT(*) as cnt
		FROM projects p
		JOIN students s ON p.student_id = s.id
		WHERE p.exhibition_id = ?
		GROUP BY s.grade
		ORDER BY s.grade`, exhibitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []GradeStat
	for rows.Next() {
		var g GradeStat
		if err := rows.Scan(&g.Grade, &g.Count); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, nil
}

func GetTop5Projects(exhibitionID int64) ([]Project, error) {
	rows, err := db.Query(`
		SELECT p.id, p.student_id, p.exhibition_id, p.name, p.description, p.github_link, p.created_at,
			s.nickname, s.grade,
			COALESCE(AVG(r.creativity),0), COALESCE(AVG(r.technical),0), COALESCE(AVG(r.completeness),0),
			COALESCE((AVG(r.creativity)+AVG(r.technical)+AVG(r.completeness))/3.0,0),
			COUNT(r.id)
		FROM projects p
		JOIN students s ON p.student_id = s.id
		LEFT JOIN reviews r ON p.id = r.project_id
		WHERE p.exhibition_id = ?
		GROUP BY p.id
		ORDER BY (AVG(r.creativity)+AVG(r.technical)+AVG(r.completeness))/3.0 DESC
		LIMIT 5`, exhibitionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.StudentID, &p.ExhibitionID, &p.Name, &p.Description, &p.GithubLink, &p.CreatedAt,
			&p.StudentName, &p.StudentGrade,
			&p.AvgCreativity, &p.AvgTechnical, &p.AvgComplete, &p.AvgScore, &p.ReviewCount); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}
