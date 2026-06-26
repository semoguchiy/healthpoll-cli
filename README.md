# healthpoll-cli

Poll HTTP health endpoints listed in an INI file and print a compact status
table.

```
go build -o healthpoll .
./healthpoll endpoints.ini --interval 5s
```
