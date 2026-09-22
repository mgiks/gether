load('ext://restart_process', 'docker_build_with_restart')

k8s_yaml("./infra/development/k8s/app-config.yaml")

k8s_yaml("./infra/development/k8s/secrets.yaml")

### API Gateway ###
api_gateway_cmd = "./infra/development/docker/api-gateway-build.sh"
if os.name == "nt":
    api_gateway_cmd = "./infra/development/docker/api-gateway-build.bat"

local_resource(
    name="api-gateway-build",
    cmd=api_gateway_cmd,
    deps=["./services/api-gateway/", "./shared/"],
    labels="build",
)

docker_build_with_restart(
    ref="gether/api-gateway",
    dockerfile="./infra/development/docker/api-gateway.Dockerfile",
    entrypoint=["/app/build/api-gateway"],
    live_update=[
        sync("./build/api-gateway", "/app/build/api-gateway"),
    ],
    context=".",
    only="./build/api-gateway",
)

k8s_yaml("./infra/development/k8s/api-gateway.yaml")

k8s_resource(
    workload="api-gateway",
    port_forwards="8080",
    resource_deps=["api-gateway-build", "rabbitmq"],
    labels="services",
)
### API Gateway End ###


### Room Service ###
room_service_cmd = "./infra/development/docker/room-service-build.sh"
if os.name == "nt":
    room_service_cmd = "./infra/development/docker/room-service-build.bat"

local_resource(
    name="room-service-build",
    cmd=room_service_cmd,
    deps=["./services/room-service/", "./shared/"],
    labels="build",
)

docker_build_with_restart(
    ref="gether/room-service",
    dockerfile="./infra/development/docker/room-service.Dockerfile",
    entrypoint=["/app/build/room-service"],
    live_update=[
        sync("build/room-service", "/app/build/room-service"),
    ],
    context=".",
    only="./build/room-service",
)

k8s_yaml("./infra/development/k8s/room-service.yaml")

k8s_resource(
    workload="room-service",
    port_forwards="9090",
    resource_deps=["room-service-build", "rabbitmq"],
    labels="services",
)
### Room Service End ###


### Auth Service ###
auth_service_cmd = "./infra/development/docker/auth-service-build.sh"
if os.name == "nt":
    auth_service_cmd = "./infra/development/docker/auth-service-build.bat"

local_resource(
    name="auth-service-build",
    cmd=auth_service_cmd,
    deps=["./services/auth-service/", "./shared/"],
    labels="build",
)

docker_build_with_restart(
    ref="gether/auth-service",
    dockerfile="./infra/development/docker/auth-service.Dockerfile",
    entrypoint=["/app/build/auth-service"],
    live_update=[
        sync("build/auth-service", "/app/build/auth-service"),
    ],
    context=".",
    only="./build/auth-service",
)

k8s_yaml("./infra/development/k8s/auth-service.yaml")

k8s_resource(
    workload="auth-service",
    port_forwards="9091",
    resource_deps=["auth-service-build"],
    labels="services",
)
### Auth Service End ###


### YT Service ###
yt_service_cmd = "./infra/development/docker/yt-service-build.sh"
if os.name == "nt":
    yt_service_cmd = "./infra/development/docker/yt-service-build.bat"

local_resource(
    name="yt-service-build",
    cmd=yt_service_cmd,
    deps=["./services/yt-service/", "./shared/"],
    labels="build",
)

docker_build_with_restart(
    ref="gether/yt-service",
    dockerfile="./infra/development/docker/yt-service.Dockerfile",
    entrypoint=["/app/build/yt-service"],
    live_update=[
        sync("build/yt-service", "/app/build/yt-service"),
    ],
    context=".",
    only="./build/yt-service",
)

k8s_yaml("./infra/development/k8s/yt-service.yaml")

k8s_resource(
    workload="yt-service",
    port_forwards="9092",
    resource_deps=["yt-service-build"],
    labels="services",
)
### YT Service End ###


### Email Service ###
email_service_cmd = "./infra/development/docker/email-service-build.sh"
if os.name == "nt":
    email_service_cmd = "./infra/development/docker/email-service-build.bat"

local_resource(
    name="email-service-build",
    cmd=email_service_cmd,
    deps=["./services/email-service/", "./shared/"],
    labels="build",
)

docker_build_with_restart(
    ref="gether/email-service",
    dockerfile="./infra/development/docker/email-service.Dockerfile",
    entrypoint=["/app/build/email-service"],
    live_update=[
        sync("build/email-service", "/app/build/email-service"),
    ],
    context=".",
    only="./build/email-service",
)

k8s_yaml("./infra/development/k8s/email-service.yaml")

k8s_resource(
    workload="email-service",
    port_forwards="9093",
    resource_deps=["email-service-build", "rabbitmq"],
    labels="services",
)
### Email Service End ###


### RabbitMQ ###
k8s_yaml("./infra/development/k8s/rabbitmq.yaml")

k8s_resource(
    workload="rabbitmq",
    port_forwards=["5672", "15672"],
    labels="tooling",
)
### RabbitMQ End ###


### Web ###
docker_build(
    ref="gether/web",
    context=".",
    dockerfile="./infra/development/docker/web.Dockerfile",
    only="./web",
    live_update=[
        sync("./web/", "/app/"),
    ],
)

k8s_yaml("./infra/development/k8s/web.yaml")

k8s_resource(
    workload="web",
    port_forwards="5173",
    labels="web",
)
### Web End ###
