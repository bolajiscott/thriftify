# Thriftify
Contribution platform


## Getting Started

#### Clone repo
`git clone git@github.com:bolajiscott/thriftify.git`

#### navigate to backend directory
`cd backend`

#### install dependencies
`go mod tidy`

#### setup relevant enviroment variable in .env
create .env file and add required enviroment variables described in env.example

#### run application 
`go run cmd/main.go`


## Usage

### Authentication

#### sign up

`curl -X POST "http://localhost:8080/api/v1/users/signup" -H "Content-Type:application/json" -d '{"firstName":"johnny", "lastName":"Spiro", "email":"johnnyspiro@gmail.com", "password":"MrSpiro001"}'`

#### login 

`curl -X POST "http://localhost:8080/api/v1/users/login" -H "Content-Type:application/json" -d '{"email":"johnnyspiro@gmail.com", "password":"MrSpiro001"}'`

#### get my user

`curl -X GET "http://localhost:8080/api/v1/users/my" -H "Content-Type:application/json" -H "Authorization: Bearer ACCESS_TOKEN"`


### Groups

#### create group

`curl -X POST "http://localhost:8080/api/v1/groups" -H "Content-Type:application/json" -H "Authorization: Bearer YOUR_TOKEN  -d '{"title":"spiro-ajo", "description":"spiro ajo wealth creation group", "contributionAmount":10000, "contributionGoal": 100000, "contributionInterval":"monthly", "maxMembers": 5}'`

#### join group

`curl -X POST "http://localhost:8080/api/v1/groups/:groupId/join" -H "Content-Type:application/json" -H "Authorization: Bearer YOUR_TOKEN"`

#### view group details

`curl -X POST "http://localhost:8080/api/v1/groups/:groupId" -H "Content-Type:application/json" -H "Authorization: Bearer YOUR_TOKEN"`

#### get my groups

`curl -X POST "http://localhost:8080/api/v1/groups/my" -H "Content-Type:application/json" -H "Authorization: Bearer YOUR_TOKEN `


#### get groups

`curl -X GET "http://localhost:8080/api/v1/groups/search" -H "Content-Type:application/json" -H "Authorization: Bearer YOUR_TOKEN `

