variable "host" {
  type    = string
  default = "localhost"
}

variable "password" {
  type    = string
}

variable "user" {
  type    = string
  default = "librarios"
}

variable "port" {
  type    = number
  default = 5432
}

variable "database" {
  type    = string
  default = "librarios"
}

env "compose" {
  url = "postgres://${var.user}:${var.password}@localhost:${var.port}/${var.database}?sslmode=disable"
  dir = "file://migrations"
}

env "prod" {
  url = "postgres://${var.user}:${var.password}@${var.host}:${var.port}/${var.database}?sslmode=disable"
  dir = "file://migrations"
}
