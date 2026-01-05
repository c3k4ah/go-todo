package models

import (
	"github.com/jinzhu/gorm"
)

var db *gorm.DB

type Task struct { 
	gorm.Model
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

func Init(database *gorm.DB) {
	db = database
	db.AutoMigrate(&Task{})
}

func (task *Task) CreateTask() *Task {
	db.NewRecord(task)
	db.Create(&task)
	return task
}

func GetAllTasks() []Task {
	var Tasks []Task
	db.Find(&Tasks)
	return Tasks
}

func GetTaskById(id uint) (*Task, *gorm.DB) {
	var task Task
	db := db.Where("id = ?", id).Find(&task)
	return &task, db
}

func DeleteTask(id uint) Task {
	var task Task
	db.Where("id = ?", id).Delete(task)
	return task
}

func (task *Task) UpdateTask() *Task {
	db.Save(&task)
	return task
}
