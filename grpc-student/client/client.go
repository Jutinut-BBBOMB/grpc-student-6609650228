package main

import (
	"context"
	"log"
	"time"

	pb "grpc-student/studentpb"

	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Could not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewStudentServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	log.Println("--- Testing GetStudent ---")
	res, err := client.GetStudent(ctx, &pb.StudentRequest{Id: 101})
	if err != nil {
		log.Fatalf("Error calling GetStudent: %v", err)
	}
	log.Printf("ID: %d | Name: %s | Major: %s | Email: %s | Phone: %s\n", res.Id, res.Name, res.Major, res.Email, res.Phone)

	// ทดสอบ ListStudents (Task 1)
	log.Println("\n--- Testing ListStudents ---")
	listRes, err := client.ListStudents(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("Error calling ListStudents: %v", err)
	}

	for _, student := range listRes.Student {
		log.Printf("ID: %d | Name: %s | Phone: %s", student.Id, student.Name, student.Phone)
	}
}
