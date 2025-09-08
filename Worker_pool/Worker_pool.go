package workerpool

import (
	"fmt"
	"sync"
	"time"
)

// Task definition
// type Task struct {
// 	ID int
// }

// creating the method for Processing Task struct
// func (t *Task) Process() {
// 	fmt.Printf("Processing task of ID :%d", t.ID)
// 	//after Processing the task sleep for 2 seconds
// 	time.Sleep(2 * time.Second)
// }

type Task interface {
	Process()
}

type EmailTask struct {
	Email       string
	Subject     string
	MessageBody string
}

func (t EmailTask) Process() {
	fmt.Printf("Sending email to %s\n", t.Email)
	// Simulate a time consuming process
	time.Sleep(2 * time.Second)
}

type ImageProcessingTask struct {
	ImageUrl string
}

// Way to process the Image
func (t ImageProcessingTask) Process() {
	fmt.Printf("Processing the image %s\n", t.ImageUrl)
	// Simulate a time consuming process
	time.Sleep(5 * time.Second)
}

// WorkerPool Definition
type WorkerPOOL struct {
	Tasks       []Task
	Concurrency int
	taskschan   chan Task
	wg          sync.WaitGroup
}

//Function to execute the WorkerPool

func (wp *WorkerPOOL) worker() {
	for task := range wp.taskschan {
		task.Process()
		wp.wg.Done()
	}
}

func (wp *WorkerPOOL) Run() {
	//Initialize the task channel
	//It is creating a 1 channel  with a buffer of len of tasks
	wp.taskschan = make(chan Task, len(wp.Tasks))

	//start Workers
	for i := 0; i < wp.Concurrency; i++ {
		go wp.worker()
	}

	//send tasks to tasks channel
	wp.wg.Add(len(wp.Tasks))
	for _, task := range wp.Tasks {
		wp.taskschan <- task
	}

	close(wp.taskschan)

	wp.wg.Wait()

}
