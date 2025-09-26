FROM alpine:3.17.1
RUN apk --no-cache add ca-certificates bash unzip curl

ARG TARGETOS
ARG TARGETARCH

ARG TERRAFORM_VERSION=1.7.1
ARG TERRAFORM_PROVIDER_SOURCE=mongodb/mongodbatlas
ARG TERRAFORM_PROVIDER_VERSION=2.0.0
ARG TERRAFORM_PROVIDER_DOWNLOAD_NAME=terraform-provider-mongodbatlas
ARG TERRAFORM_NATIVE_PROVIDER_BINARY=terraform-provider-mongodbatlas_v2.0.0
ARG TERRAFORM_PROVIDER_DOWNLOAD_URL_PREFIX=https://releases.hashicorp.com/${TERRAFORM_PROVIDER_DOWNLOAD_NAME}/${TERRAFORM_PROVIDER_VERSION}

ADD bin/${TARGETOS}_${TARGETARCH}/provider /usr/local/bin/provider

ENV USER_ID=65532

ENV PLUGIN_DIR=/terraform/provider-mirror/registry.terraform.io/${TERRAFORM_PROVIDER_SOURCE}/${TERRAFORM_PROVIDER_VERSION}/${TARGETOS}_${TARGETARCH}
ENV TF_CLI_CONFIG_FILE=/terraform/.terraformrc
ENV TF_FORK=0

RUN mkdir -p ${PLUGIN_DIR}

# Download Terraform binary (changed to use curl + unzip instead of ADD URL to avoid 404 issues)
RUN curl -fsSL https://releases.hashicorp.com/terraform/${TERRAFORM_VERSION}/terraform_${TERRAFORM_VERSION}_${TARGETOS}_${TARGETARCH}.zip -o /tmp/terraform.zip \
 && unzip /tmp/terraform.zip -d /usr/local/bin \
 && chmod +x /usr/local/bin/terraform \
 && rm -f /tmp/terraform.zip

# Download Terraform provider plugin
RUN curl -fsSL ${TERRAFORM_PROVIDER_DOWNLOAD_URL_PREFIX}/${TERRAFORM_PROVIDER_DOWNLOAD_NAME}_${TERRAFORM_PROVIDER_VERSION}_${TARGETOS}_${TARGETARCH}.zip -o /tmp/provider.zip \
 && unzip /tmp/provider.zip -d ${PLUGIN_DIR} \
 && chmod +x ${PLUGIN_DIR}/* \
 && rm -f /tmp/provider.zip \
 && chown -R ${USER_ID}:${USER_ID} /terraform

# Provider runtime environment variables
ENV TERRAFORM_VERSION=${TERRAFORM_VERSION}
ENV TERRAFORM_PROVIDER_SOURCE=${TERRAFORM_PROVIDER_SOURCE}
ENV TERRAFORM_PROVIDER_VERSION=${TERRAFORM_PROVIDER_VERSION}
ENV TERRAFORM_NATIVE_PROVIDER_PATH=${PLUGIN_DIR}/${TERRAFORM_NATIVE_PROVIDER_BINARY}

USER ${USER_ID}
EXPOSE 8080

ENTRYPOINT ["provider"]
