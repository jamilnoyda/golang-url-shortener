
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

  docker commands


` docker build -t url-shortener .`
`docker tag url-shortener jamilnoyda/url-shortener:latest`
`docker push jamilnoyda/url-shortener:latest`

`docker run jamilnoyda/url-shortener:latest`