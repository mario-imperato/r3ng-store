#!/bin/bash

# add --with-bak if needed
# commons
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name App --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name BidTextPair --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name BucketKeyPair --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name CodeTextPair --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name Contact --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name FileInfo --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name FileRef --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name Href --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name NameValuePair --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name OrgInfo --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name Poi --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name SysInfo --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./commons/schema.yml --name UserRole --out-dir ../.. --with-format

# cms_commons
tpm-morphia-cli gen entity --schema-file ./cms_commons/schema.yml --name Content --out-dir ../.. --with-format

# api-cms
tpm-morphia-cli gen entity --schema-file ./cms/schema.yml --name Card --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./cms/schema.yml --name FileSet --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./cms/schema.yml --name Page --out-dir ../.. --with-format


# api-core
tpm-morphia-cli gen entity --schema-file ./system/schema.yml --name sequence --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./system/schema.yml --name domain --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./system/schema.yml --name site --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./system/schema.yml --name user --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./system/schema.yml --name session --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./system/schema.yml --name keyValue --out-dir ../.. --with-format
tpm-morphia-cli gen entity --schema-file ./system/schema.yml --name keyValuePackage --out-dir ../.. --with-format

# S£ Events
tpm-morphia-cli gen entity --schema-file ./s3-events/schema.yml --name ObjectStoreEvent --out-dir ../.. --with-format
