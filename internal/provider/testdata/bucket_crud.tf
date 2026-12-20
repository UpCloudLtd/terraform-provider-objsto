variable "bucket_name" {
  type    = string
  default = "objsto-acc-test"
}

variable "object_message" {
  type    = string
  default = "Hello objsto!"
}

variable "object_key" {
  type    = string
  default = "hello.json"
}

variable "object_content_type" {
  type    = string
  default = "application/json"
}

resource "objsto_bucket" "this" {
  bucket = var.bucket_name
}

resource "objsto_object" "this" {
  bucket       = objsto_bucket.this.bucket
  key          = var.object_key
  content_type = var.object_content_type
  content = jsonencode({
    message = var.object_message
  })
}
