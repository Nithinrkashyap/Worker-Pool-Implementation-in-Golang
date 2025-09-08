package main

import workpool "Worker_Pool/Worker_pool"

func main() {
	//Create new tasks
	tasks := []workpool.Task{
		&workpool.EmailTask{Email: "email1@codeheim.io", Subject: "test", MessageBody: "test"},
		&workpool.ImageProcessingTask{ImageUrl: "/images/sample1.jpg"},
		&workpool.EmailTask{Email: "email2@codeheim.io", Subject: "test", MessageBody: "test"},
		&workpool.ImageProcessingTask{ImageUrl: "/images/sample2.jpg"},
		&workpool.EmailTask{Email: "email3@codeheim.io", Subject: "test", MessageBody: "test"},
		&workpool.ImageProcessingTask{ImageUrl: "/images/sample3.jpg"},
		&workpool.EmailTask{Email: "email4@codeheim.io", Subject: "test", MessageBody: "test"},
		&workpool.ImageProcessingTask{ImageUrl: "/images/sample4.jpg"},
		&workpool.EmailTask{Email: "email5@codeheim.io", Subject: "test", MessageBody: "test"},
		&workpool.ImageProcessingTask{ImageUrl: "/images/sample5.jpg"},
	}

	//lets initialize 20 tasks
	// for i := 0; i < 20; i++ {
	// 	tasks[i] = Task{ID: i + 1}
	// 	print(tasks[i].ID)
	// }

	//Create a worker Pool
	// wp := workpool.WorkerPOOL{
	// 	Tasks:       tasks,
	// 	concurrency: 5,
	// }

	wp := workpool.WorkerPOOL{
		Tasks:       tasks,
		Concurrency: 5,
	}

	wp.Run()
}
