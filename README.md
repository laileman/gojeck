# gojeck
gojeck is a tiny tool to validate jenkinsfile.

## Usage
```bash
gojeck -j <jenkinsfile path> -n <jenkins name> -c <config path>
```
```bash
gojeck -h
  -j string
    	jenkinsfile path
  -n string
    	jenkins name (default "local")
  -c string
    	config path (default "~/.config/gojeck.yml")

```
ojeck.yml
```yaml
- name: local
  url: http://localhost:8080
  username: admin
  password: admin # password or token
```
it will use local jenkins server to validate jenkinsfile.

build
```bash
go build -o gojeck
```