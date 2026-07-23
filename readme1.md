```
dormitory-mgmt/
|-- Dockerfile
|-- docker-compose.yaml
|-- main.go
|-- go.mod
```
其中：
- ```Dockerfile```:告诉`Docker`如何构建Go应用镜像
- ```docker-compose.yml```:告诉`Docker`需要启动哪些服务，以及服务之间如何连接
### 1.执行命令
```docker compose up --build```


`Docker Compose`会先寻找当前目录:
   ` DORMITORY-MGMT` 里面的`docker-compose.yml`
```
services:
    app:
        build: .
        ports:
            - "8080:8080"
        
    db:
        image: mysql:8.0
```
`Compose`看到两个服务：
`app`
`db`


也就是
```
Go服务
Mysql数据库
```

## 第一阶段：读取compose文件
`Docker Compose`解析：    
```
services:
```
发现
```
app:
    build: .
```
意思是：使用当前目录的Dockerfile构建镜像
db服务
```
db:
    image: mysql:8.0
```
意思是：不自己构建，直接拉取MYSQL官方镜像
## 第二阶段：构建Go镜像
`--build`
所以强制构建，Docker读取`Dockerfile`
例如
```
FROM golang:1.22-alpine

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN build -o main .

CMD ["./main"]
```
执行过程：
1. 创建Go编译环境


2. 创建工作目录 `WORKDIR /app`
容器里面：
```
/
|--app
```
后面所有命令都在`/app` 执行


3. 复制依赖文件
将`go.mod` `go.sum`复制到容器`/app`


4. 下载依赖
`RUN go mod download` 如 `gin、gorm、mysql、driver`等
5. 复制项目代码
你的
```
main.go
handlers
middleware
```
变成
```
/app
|--main.go
|--handlers
|--middleware
```
6. 编译
生成`/app/main`可执行文件
最终镜像`dormitory-mgmt-app`

## 第三阶段：创建容器
镜像有了
```
dormitory-mgmt-app
```
Compse创建
```
dormitory-mgmt-app-1
```
然后执行`Dockerfile`
```
CMD ["./main"]
```
相当于进入容器
```
cd /app
```
执行    
```
./main
```
Go服务启动

## 第四阶段：启动MySQL
拉取`mysql:8.0`

创建`dormitory-mgmt-db-1`

里面运行`mysqld`

## 第五阶段：建立网络
`Compose`会自动创建网络:
```
app---------db
Go程序-----Mysql
```
所以你的`Go`配置
不能写：
```DB_HOST=localhost```

因为`localhost`代表容器自己
应该 `DB_HOST=db`

因为`compose`中   
```
services:
    db:
```
服务名就是`DNS`名

## 第六阶段：端口映射

例如：

```
docker-compose.yml:

ports:
  - "8080:8080"
  ```

含义：
```
Mac电脑                 Docker

localhost:8080  --->   app容器:8080
```

所以浏览器：

http://localhost:8080

访问你的 Go 服务。

整个流程图
执行:
```
     docker compose up --build


               |
               ↓

      读取 docker-compose.yml


               |
               ↓


            发现两个服务

       app              db

        |                |
        |                |
        ↓                ↓

读取Dockerfile       拉取mysql镜像


        |                |
        ↓                ↓

go build             mysql启动


        |                |
        ↓                ↓

Go容器运行          MySQL容器运行


             |
             ↓

         ./main启动


             |
             ↓

      localhost:8080访问
```
所以本质上：

docker compose 不是运行你的代码，而是按照 docker-compose.yml 的描述，自动完成：构建镜像 → 创建容器 → 配置网络 → 启动服务。

你这个项目目前已经是一个标准的「Go + MySQL 容器化部署结构」。