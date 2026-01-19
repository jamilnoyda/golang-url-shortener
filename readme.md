
## apis 

1. 
  ```
  curl -X POST http://localhost:8080/create-shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'
  ```
2. 
  ```
    curl http://localhost:8080/short
  ```


## docker commands


` docker build -t url-shortener .`

`docker tag url-shortener jamilnoyda/url-shortener:latest`

`docker push jamilnoyda/url-shortener:latest`

`docker run -p 8080:8080 jamilnoyda/url-shortener:latest`


## features
  - docker image pushed into docker hub
  - https://hub.docker.com/repository/docker/jamilnoyda/url-shortener/tags
  - https://github.com/jamilnoyda/golang-url-shortener
  -  mutex locking for Thread-safe
  - neat and clean code

## scope of improvement
  - need to write test cases
  - github actions workflow for build and test and push image into docker hub
  - Logging - Request/response logging middleware
  - api limit for each api
  - redis for in memory database