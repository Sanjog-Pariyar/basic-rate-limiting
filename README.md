# Rate Limiting app using Go and Redis

A Rate-Limiter app built using Go and uses Redis


## Technical Stack

- Go
- Redis

## How it works

This app will block connections from a client after surpassing certain amount of requests (default: 20) per time (default: 10 sec)

The application will return after each request the following headers. That will let the user know how many requests they have remaining before the run over the limit.

On the 10th run server should return an HTTP status code of **429 Too Many Requests**

### Cookies

User identification based on cookies, on first request user will receive a cookie if it not exists
`CookieName: user-limiter`
`CookieValue: md5(<current time>)`
`<current time>` - request time in a format: `2006-01-02 15:04:05.999999999 -0700 MST`

#### Status codes

`200 - OK` - responded `PONG`

`406 - Not Acceptable` - could not read cookie from request, it may have effect when cookies not allowed on browser side

`429 - To Many Requests` - user send more than 10 requests / 10sec

#### Headers

`X-RateLimit-Limit: 20` - allowed number of limits per 10sec

`X-RateLimit-Remaining: 19` - number of left request in 10sec window

### Env variables:

- API_HOST - host that server is listening on, default is all interfaces
- API_PORT - port that server is listening on, default is 5000
- REDIS_HOST - host for redis instance
- REDIS_PORT - port for redis instance, default is 6379
- REDIS_PASSWORD - password for redis. Running redis by docker-compose, there's no password.