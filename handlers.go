package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleCreateStudent(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Nickname string `json:"nickname"`
		Grade    string `json:"grade"`
		Class    string `json:"class"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求数据")
		return
	}
	body.Nickname = strings.TrimSpace(body.Nickname)
	body.Class = strings.TrimSpace(body.Class)
	if body.Nickname == "" || body.Class == "" {
		writeError(w, http.StatusBadRequest, "昵称和班级不能为空")
		return
	}
	validGrades := map[string]bool{"初一": true, "初二": true, "初三": true}
	if !validGrades[body.Grade] {
		writeError(w, http.StatusBadRequest, "年级必须是初一、初二或初三")
		return
	}
	s, err := CreateStudent(body.Nickname, body.Grade, body.Class)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "创建学生失败")
		return
	}
	writeJSON(w, http.StatusCreated, s)
}

func handleListStudents(w http.ResponseWriter, r *http.Request) {
	list, err := ListStudents()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询学生列表失败")
		return
	}
	if list == nil {
		list = []Student{}
	}
	writeJSON(w, http.StatusOK, list)
}

func handleCreateExhibition(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求数据")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "展览名称不能为空")
		return
	}
	e, err := CreateExhibition(body.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "创建展览失败")
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func handleListExhibitions(w http.ResponseWriter, r *http.Request) {
	list, err := ListExhibitions()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询展览列表失败")
		return
	}
	if list == nil {
		list = []Exhibition{}
	}
	writeJSON(w, http.StatusOK, list)
}

func handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var body struct {
		StudentID    int64  `json:"student_id"`
		ExhibitionID int64  `json:"exhibition_id"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		GithubLink   string `json:"github_link"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求数据")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "项目名称不能为空")
		return
	}
	p, err := CreateProject(body.StudentID, body.ExhibitionID, body.Name, body.Description, body.GithubLink)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			writeError(w, http.StatusConflict, "该学生在此展览中已提交项目，每人每次展览只能提交一个")
			return
		}
		writeError(w, http.StatusInternalServerError, "提交项目失败")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func handleListProjects(w http.ResponseWriter, r *http.Request) {
	exIDStr := r.URL.Query().Get("exhibition_id")
	if exIDStr == "" {
		ex, err := GetLatestExhibition()
		if err != nil || ex == nil {
			writeJSON(w, http.StatusOK, []Project{})
			return
		}
		exIDStr = strconv.FormatInt(ex.ID, 10)
	}
	exID, err := strconv.ParseInt(exIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的展览ID")
		return
	}
	list, err := ListProjectsByExhibition(exID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询项目列表失败")
		return
	}
	if list == nil {
		list = []Project{}
	}
	writeJSON(w, http.StatusOK, list)
}

func handleCreateReview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ReviewerID   int64 `json:"reviewer_id"`
		ProjectID    int64 `json:"project_id"`
		Creativity   int   `json:"creativity"`
		Technical    int   `json:"technical"`
		Completeness int   `json:"completeness"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "无效的请求数据")
		return
	}
	if body.Creativity < 1 || body.Creativity > 5 || body.Technical < 1 || body.Technical > 5 || body.Completeness < 1 || body.Completeness > 5 {
		writeError(w, http.StatusBadRequest, "评分必须在1-5之间")
		return
	}
	proj, err := GetProjectByID(body.ProjectID)
	if err != nil {
		writeError(w, http.StatusNotFound, "项目不存在")
		return
	}
	if proj.StudentID == body.ReviewerID {
		writeError(w, http.StatusForbidden, "不能给自己的项目打分")
		return
	}
	exists, err := HasReviewed(body.ReviewerID, body.ProjectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "检查评分记录失败")
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "你已经评价过该项目，每人每个项目只能评一次")
		return
	}
	rv, err := CreateReview(body.ReviewerID, body.ProjectID, body.Creativity, body.Technical, body.Completeness)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "提交评分失败")
		return
	}
	writeJSON(w, http.StatusCreated, rv)
}

func handleGradeStats(w http.ResponseWriter, r *http.Request) {
	exIDStr := r.URL.Query().Get("exhibition_id")
	if exIDStr == "" {
		ex, err := GetLatestExhibition()
		if err != nil || ex == nil {
			writeJSON(w, http.StatusOK, []GradeStat{})
			return
		}
		exIDStr = strconv.FormatInt(ex.ID, 10)
	}
	exID, err := strconv.ParseInt(exIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的展览ID")
		return
	}
	stats, err := GetGradeStats(exID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询统计失败")
		return
	}
	if stats == nil {
		stats = []GradeStat{}
	}
	writeJSON(w, http.StatusOK, stats)
}

func handleTop5(w http.ResponseWriter, r *http.Request) {
	exIDStr := r.URL.Query().Get("exhibition_id")
	if exIDStr == "" {
		ex, err := GetLatestExhibition()
		if err != nil || ex == nil {
			writeJSON(w, http.StatusOK, []Project{})
			return
		}
		exIDStr = strconv.FormatInt(ex.ID, 10)
	}
	exID, err := strconv.ParseInt(exIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的展览ID")
		return
	}
	list, err := GetTop5Projects(exID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "查询排行失败")
		return
	}
	if list == nil {
		list = []Project{}
	}
	writeJSON(w, http.StatusOK, list)
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/students", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleListStudents(w, r)
		case http.MethodPost:
			handleCreateStudent(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		}
	})
	mux.HandleFunc("/api/exhibitions", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleListExhibitions(w, r)
		case http.MethodPost:
			handleCreateExhibition(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		}
	})
	mux.HandleFunc("/api/projects", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleListProjects(w, r)
		case http.MethodPost:
			handleCreateProject(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		}
	})
	mux.HandleFunc("/api/reviews", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handleCreateReview(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		}
	})
	mux.HandleFunc("/api/stats/grade", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "方法不允许")
			return
		}
		handleGradeStats(w, r)
	})
	mux.HandleFunc("/api/stats/top5", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "方法不允许")
			return
		}
		handleTop5(w, r)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, indexHTML)
	})
}
