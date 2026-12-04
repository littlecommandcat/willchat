# WillChat

![Rust](https://img.shields.io/badge/Rust-1.99.1-000000.svg?logo=rust&logoColor=dark)
![Python](https://img.shields.io/badge/python-3.12-blue.svg?logo=Python&logoColor=dark)
![Go](https://img.shields.io/badge/go-1.27.3-00ADD8?style=flatsquare&logo=go&logoColor=dark)
![Node](https://img.shields.io/badge/Node.js-26.13.1-5FA04E?logo=nodedotjs&logoColor=dark)

> [!WARNING]
> This repository is still a study project. Please **do not** open any pull requests before 2026/12/31

## How to use

See examples [here](examples/example.md)

## Requirements

```bash
go mod download
```

## Build

`build/linux.sh` or `build-windows.bat` and output at `bin/<system>`

## Docker

Install Docker with Docker Compose support (on Windows, use Docker Desktop with Linux containers), then run from the repository root:

```sh
docker compose up -d --build
```

This starts the backend and Redis. The backend waits for Redis to become healthy before starting.
The backend image also checks `/health` every 30 seconds; use `docker compose ps` to see container health.

- API: `http://localhost:8080`
- Health check: `http://localhost:8080/health`
- WebSocket: `ws://localhost:8080/ws`

The host port defaults to `8080`; set `PORT` in your shell or root `.env` to change it. No `.env` file is required. Compose supplies the container's Redis settings directly; the existing `REDIS_ADDR`, `REDIS_PASSWORD`, and `REDIS_DB` values in `.env` are not used by this stack. The Redis address in `compose.yaml` is XOR-encoded to match the application's current configuration format.

Redis is accessible only within the Compose network, and its data is persisted in the `redis-data` volume. Local `.env` files and credentials are excluded from the image build context. The backend image uses a multi-stage build and runs as a non-root user.

```sh
# View backend logs
docker compose logs -f backend

# Stop the stack (keep Redis data)
docker compose down

# Stop the stack and delete Redis data
docker compose down -v
```

## Apps

- [Web](/apps/web/)
  - [React](/apps/web/README.md)

- [Desktop](/apps/desktop/)
  - [Python](/apps/desktop/python/)
  - [Rust](/apps/desktop/rust/)

- [Example](/examples/)
  - [auth](/examples/auth/)
  - [chat](/examples/chat/)
  - [client](/examples/client/)
  - [groups](/examples/groups/)
  - [health](/examples/health/)
  - [security](/examples/security/)
  - [websocket](/examples/websocket/)

## References

### Gin

https://gin-gonic.com/

https://ithelp.ithome.com.tw/articles/10244740

https://golang.com.tw/doc/tutorial/web-service-gin

### Websocket

https://willh.gitbook.io/build-web-application-with-golang-zhtw/08.0/08.2

https://github.com/gorilla/websocket

https://ithelp.ithome.com.tw/articles/10305994

https://golangbot.com/go-websocket-server/

## Contributors

<a href="https://github.com/littlecommandcat/willchat/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=littlecommandcat/willchat" alt="Contributors">
</a>

## LICENSE

This project is licensed under the [GNU General Public License v3.0](/LICENSE), allowing you to freely copy, modify, and use it in your projects under the same license