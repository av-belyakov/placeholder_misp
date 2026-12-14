ARG BUILD_IMAGE_NAME=golang:1.27.5-alpine
ARG IMAGE_NAME=alpine

FROM ${BUILD_IMAGE_NAME} AS pmisp_packages_image
ENV PATH=/usr/local/go/bin:$PATH
WORKDIR /go/src
COPY go.mod go.sum ./
RUN echo 'packages_image' && \
    go mod download

FROM ${BUILD_IMAGE_NAME} AS pmisp_build_image
LABEL temporary=''
ARG BRANCH
ARG VERSION
# эта переменная окружения нужна для сборки приложения go с поддержкой cgo
# то есть с использованием кода C при сборке
# это требование библиотеки go для взаимодействия с sqlite3
# но здесь мы её отключаем и полностью убираем поддержку C так как используем
# для доступа к базе Sqlite3 другой драйвер и ORM Gorm
ENV CGO_ENABLED=0
WORKDIR /go/
COPY --from=pmisp_packages_image /go ./
RUN echo -e "pmisp_build_image" && \
    rm -r ./src && \
    apk add --no-cache git && \
    git clone -b ${BRANCH} https://github.com/av-belyakov/placeholder_misp.git  ./src/${VERSION}/ && \
    go build -C ./src/${VERSION}/cmd/ -o ../app

FROM ${IMAGE_NAME}
LABEL author='Artemij Belyakov'
#аргумент STATUS содержит режим запуска приложения prod или development
#если значение содержит запись development, то в таком режиме и будет
#работать приложение, во всех остальных случаях режим работы prod
ARG STATUS
ARG VERSION
ARG USERNAME=dockeruser
ARG US_DIR=/opt/placeholder_misp
ENV GO_PHMISP_MAIN=${STATUS}
RUN addgroup --g 1500 groupcontainer && \ 
    adduser -u 1500 -G groupcontainer -D ${USERNAME} --home ${US_DIR}
USER ${USERNAME}
WORKDIR ${US_DIR}
RUN mkdir ./logs ./sqlite3
COPY --from=pmisp_build_image /go/src/${VERSION}/app ./
COPY README.md ./ 
COPY version ./
COPY backupdb/*.db ./backupdb/
COPY config/* ./config/
COPY rules/* ./rules/

ENTRYPOINT [ "./app" ]
