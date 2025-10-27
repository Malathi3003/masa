 Go User Age API - Setup and Run Guide

A simple REST API built with Go (Golang), Fiber, and MySQL to manage user data and calculate ages.

Prerequisites
Before running this project, make sure you have the following installed:

1. Go (version 1.21 or above)

2. MySQL Server (version 8 or above)

3. Visual Studio Code (optional, for editing)

4. Git (for cloning or version control)

Project Setup
1. Clone or copy the project

   bash
   git clone https://github.com/Malathi3003/masa.git
   cd masa
   
   (If copied manually, open the folder directly in your editor.)

2. Open the project in VS Code

   bash
   code .
   
3. Initialize Go modules

   bash
   go mod tidy
 
   This command downloads all required dependencies automatically.

 Database Setup

1. Start your MySQL server.

2. Create a database:

   sql
   CREATE DATABASE users;

3. Run the SQL script (CreateTb.sql):

   sql
   USE users;
   SOURCE ./path/to/CreateTb.sql; 

   Ensure the users table is created successfully.

4. Update database credentials in main.go:

   go
   dbUser := "root"
   dbPass := "1234"
   dbHost := "localhost"
   dbPort := "3306"
   dbName := "users"
   
 Running the Project

1. Open your terminal and navigate to the server folder:

   bash
   cd cmd/server
   
2. Run the project:

   bash
   go run main.go
   
3. If everything is set up correctly, you should see:
   
   Connected to MySQL successfully!
   Server started at http://localhost:8080
   
4. Open your browser and go to:
   
   http://localhost:8080  

   You should see the message:
   
   Go User Age API is running!
 
 Troubleshooting

1. Error: Unknown database 'users'

    Ensure the database exists and matches the name in main.go.

2. Error: Cannot connect to MySQL

    Verify that MySQL is running and your credentials are correct.

3. Error: Missing dependencies (e.g., Fiber or validator not found)

    Run the following command again:

     bash
     go mod tidy
     
The project should now be running successfully. You can proceed to test API endpoints or extend the functionality further.