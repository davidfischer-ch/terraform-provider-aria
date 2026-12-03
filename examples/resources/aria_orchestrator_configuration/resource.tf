# main.tf

variable "some_password" {
  type      = string
  sensitive = true
}

resource "aria_orchestrator_category" "my_company" {
  name      = "MyCompany"
  type      = "ConfigurationElementCategory"
  parent_id = ""
}

resource "aria_orchestrator_configuration" "Dummy" {
  name        = "Dummy Config"
  description = "Example configuration showing all (manageable) attribute types."
  category_id = aria_orchestrator_category.my_company.id
  version     = "0.1.0"

  attributes = [
    {
      name        = "someString"
      description = "Some string value"
      type        = "string"
      value = {
        string = {
          value = "some value"
        }
      }
    },
    {
      name        = "someBoolean"
      description = "Some boolean value"
      type        = "boolean"
      value = {
        boolean = {
          value = true
        }
      }
    },
    {
      name        = "someInteger"
      description = "Some integer value"
      type        = "number"
      value = {
        number = {
          value = 42
        }
      }
    },
    {
      name        = "someFloat"
      description = "Some float value"
      type        = "number"
      value = {
        number = {
          value = 3.141592
        }
      }
    },
    {
      name        = "restServer"
      description = "Some REST Host"
      type        = "REST:RESTHost"
      value = {
        sdk_object = {
          id   = "08bb4b24-2f8e-4d4a-ba6f-07c8aa7b3c2d"
          type = "REST:RESTHost"
        }
      }
    },
    {
      name        = "someArrayOfString"
      description = "Some array of string"
      type        = "Array/string"
      value = {
        array = {
          elements = [
            {
              string = {
                value = "foo"
              }
            },
            {
              string = {
                value = "bar"
              }
            }
          ]
        }
      }
    },
    {
      name        = "someSecureString"
      description = "Some secure string value"
      type        = "SecureString"
      value = {
        secure_string = {
          # Write-only, Terraform never stores it. Changing it updates the configuration.
          value = var.some_password
        }
      }
    }
  ]

  # If required...
  force_delete = true
}
