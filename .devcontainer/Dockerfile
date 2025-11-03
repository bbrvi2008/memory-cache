FROM golang:1.25.3-bookworm

# Установка git для работы с Go модулями
RUN apt-get update && apt-get install -y git && rm -rf /var/lib/apt/lists/*

# Настройка рабочей директории
WORKDIR /workspace

# Базовые переменные окружения Go
ENV GO111MODULE=on \
    CGO_ENABLED=1 \
    GOOS=linux \
    GOARCH=amd64

# Настройка пользователя (опционально, для лучшей совместимости)
ARG USERNAME=vscode
ARG USER_UID=1000
ARG USER_GID=$USER_UID

# Создание non-root пользователя
RUN groupadd --gid $USER_GID $USERNAME \
    && useradd --uid $USER_UID --gid $USER_GID -m $USERNAME \
    && apt-get update \
    && apt-get install -y sudo \
    && echo $USERNAME ALL=\(root\) NOPASSWD:ALL > /etc/sudoers.d/$USERNAME \
    && chmod 0440 /etc/sudoers.d/$USERNAME

USER $USERNAME

# Добавить Go bin в PATH для пользователя
ENV PATH="/home/vscode/go/bin:${PATH}"

# Предустановка Go tools от имени пользователя (опционально)
RUN go install golang.org/x/tools/gopls@latest && \
    go install github.com/go-delve/delve/cmd/dlv@latest

