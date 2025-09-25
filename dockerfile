# ===========================
# Stage 1: build Terraform
# ===========================
FROM debian:bullseye as terraform-builder

RUN apt-get update && \
    apt-get install -y curl unzip ca-certificates && \
    curl -fsSL https://releases.hashicorp.com/terraform/1.7.7/terraform_1.7.7_linux_amd64.zip -o terraform.zip && \
    unzip terraform.zip && \
    mv terraform /usr/local/bin/terraform && \
    rm terraform.zip

# ===========================
# Stage 2: final runtime
# ===========================
FROM gcr.io/distroless/base-debian11

# Copy terraform binary
COPY --from=terraform-builder /usr/local/bin/terraform /usr/local/bin/

# Copy provider binary (your controller)
COPY provider-mongodb-controller /usr/local/bin/

# Ensure terraform is in PATH for upjet
ENV PATH="/usr/local/bin:${PATH}"

ENTRYPOINT ["/usr/local/bin/provider-mongodb-controller"]

