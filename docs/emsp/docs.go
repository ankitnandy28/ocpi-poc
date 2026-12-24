// Package emsp contains the generated Swagger specification.
// Code generated for the OCPI two-server Echo POC. DO NOT EDIT.
package emsp

import "github.com/swaggo/swag"

const docTemplate = `{
  "swagger": "2.0",
  "info": {
    "title": "Mock eMSP API",
    "version": "1.0",
    "description": "Mock eMSP running on Echo. Exposes symmetric OCPI Credentials, Discovery and Locations receiver endpoints, and local demonstration endpoints."
  },
  "host": "localhost:8083",
  "basePath": "/",
  "schemes": [
    "http"
  ],
  "tags": [
    {
      "name": "health"
    },
    {
      "name": "emsp"
    },
    {
      "name": "discovery"
    },
    {
      "name": "locations-receiver"
    },
    {
      "name": "credentials"
    }
  ],
  "securityDefinitions": {
    "TokenAuth": {
      "type": "apiKey",
      "name": "Authorization",
      "in": "header",
      "description": "Use: Token <base64-encoded receiver token>."
    }
  },
  "paths": {
    "/": {
      "get": {
        "summary": "eMSP health check",
        "tags": [
          "health"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "eMSP is running",
            "schema": {
              "type": "string"
            }
          }
        }
      }
    },
    "/emsp/locations": {
      "get": {
        "summary": "Fetch all CPO locations",
        "tags": [
          "emsp"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "Fetched locations",
            "schema": {
              "$ref": "#/definitions/models.EMSPReply"
            }
          },
          "502": {
            "description": "Upstream OCPI request failed",
            "schema": {
              "$ref": "#/definitions/models.ErrorReply"
            }
          },
          "503": {
            "description": "Registration incomplete",
            "schema": {
              "$ref": "#/definitions/models.ErrorReply"
            }
          }
        }
      }
    },
    "/emsp/state": {
      "get": {
        "summary": "Get eMSP registration state",
        "tags": [
          "emsp"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "Non-secret registration state",
            "schema": {
              "type": "object",
              "additionalProperties": {
                "type": "string"
              }
            }
          }
        }
      }
    },
    "/ocpi/versions": {
      "get": {
        "summary": "Get supported eMSP OCPI versions",
        "tags": [
          "discovery"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "Supported versions",
            "schema": {
              "$ref": "#/definitions/models.OCPIVersionsReply"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "parameters": [
          {
            "type": "string",
            "name": "X-Request-ID",
            "in": "header",
            "description": "Unique OCPI request identifier. The response echoes this value.",
            "required": true
          },
          {
            "type": "string",
            "name": "X-Correlation-ID",
            "in": "header",
            "description": "OCPI correlation identifier. The response echoes this value.",
            "required": true
          }
        ],
        "security": [
          {
            "TokenAuth": []
          }
        ]
      }
    },
    "/ocpi/2.2.1": {
      "get": {
        "summary": "Get eMSP OCPI Version Details",
        "tags": [
          "discovery"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "Available modules",
            "schema": {
              "$ref": "#/definitions/models.OCPIVersionDetailsReply"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "parameters": [
          {
            "type": "string",
            "name": "X-Request-ID",
            "in": "header",
            "description": "Unique OCPI request identifier. The response echoes this value.",
            "required": true
          },
          {
            "type": "string",
            "name": "X-Correlation-ID",
            "in": "header",
            "description": "OCPI correlation identifier. The response echoes this value.",
            "required": true
          }
        ],
        "security": [
          {
            "TokenAuth": []
          }
        ]
      }
    },
    "/ocpi/2.2.1/locations/{country_code}/{party_id}/{location_id}": {
      "get": {
        "summary": "Get received OCPI location",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          }
        ]
      },
      "put": {
        "summary": "Create or replace received OCPI location",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/models.OCPILocation"
            }
          }
        ]
      },
      "patch": {
        "summary": "Partially update received OCPI location",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/models.OCPILocation"
            }
          }
        ]
      }
    },
    "/ocpi/2.2.1/locations/{country_code}/{party_id}/{location_id}/{evse_uid}": {
      "get": {
        "summary": "Get received EVSE",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "evse_uid",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          }
        ]
      },
      "put": {
        "summary": "Create or replace received EVSE",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "evse_uid",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/models.OCPIEVSE"
            }
          }
        ]
      },
      "patch": {
        "summary": "Partially update received EVSE",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "evse_uid",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/models.OCPIEVSE"
            }
          }
        ]
      }
    },
    "/ocpi/2.2.1/locations/{country_code}/{party_id}/{location_id}/{evse_uid}/{connector_id}": {
      "get": {
        "summary": "Get received connector",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "evse_uid",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "connector_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          }
        ]
      },
      "put": {
        "summary": "Create or replace received connector",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "evse_uid",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "connector_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/models.OCPIConnector"
            }
          }
        ]
      },
      "patch": {
        "summary": "Partially update received connector",
        "tags": [
          "locations-receiver"
        ],
        "produces": [
          "application/json"
        ],
        "responses": {
          "200": {
            "description": "OCPI success",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid OCPI request or missing headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "401": {
            "description": "Invalid receiver token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "404": {
            "description": "Resource not found",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ],
        "parameters": [
          {
            "name": "country_code",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "party_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "location_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "evse_uid",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "connector_id",
            "in": "path",
            "required": true,
            "type": "string"
          },
          {
            "name": "X-Request-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "Unique OCPI request ID."
          },
          {
            "name": "X-Correlation-ID",
            "in": "header",
            "required": true,
            "type": "string",
            "description": "OCPI correlation ID."
          },
          {
            "name": "body",
            "in": "body",
            "required": true,
            "schema": {
              "$ref": "#/definitions/models.OCPIConnector"
            }
          }
        ]
      }
    },
    "/ocpi/2.2.1/credentials": {
      "get": {
        "summary": "Get eMSP credentials",
        "tags": [
          "credentials"
        ],
        "produces": [
          "application/json"
        ],
        "parameters": [
          {
            "type": "string",
            "name": "X-Request-ID",
            "in": "header",
            "description": "Unique OCPI request identifier. The response echoes this value.",
            "required": true
          },
          {
            "type": "string",
            "name": "X-Correlation-ID",
            "in": "header",
            "description": "OCPI correlation identifier. The response echoes this value.",
            "required": true
          }
        ],
        "responses": {
          "200": {
            "description": "Credentials to access the eMSP platform",
            "schema": {
              "$ref": "#/definitions/models.OCPICredentialsReply"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid request headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "401": {
            "description": "Unknown token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ]
      },
      "post": {
        "summary": "Register a peer with the eMSP",
        "tags": [
          "credentials"
        ],
        "consumes": [
          "application/json"
        ],
        "produces": [
          "application/json"
        ],
        "parameters": [
          {
            "type": "string",
            "name": "X-Request-ID",
            "in": "header",
            "description": "Unique OCPI request identifier. The response echoes this value.",
            "required": true
          },
          {
            "type": "string",
            "name": "X-Correlation-ID",
            "in": "header",
            "description": "OCPI correlation identifier. The response echoes this value.",
            "required": true
          },
          {
            "name": "credentials",
            "in": "body",
            "required": true,
            "description": "Peer credentials",
            "schema": {
              "$ref": "#/definitions/models.OCPICredentials"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Credentials exchange completed",
            "schema": {
              "$ref": "#/definitions/models.OCPICredentialsReply"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid Credentials object",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "401": {
            "description": "Unknown token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "405": {
            "description": "Peer is already registered; use PUT",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "502": {
            "description": "Peer endpoint discovery failed",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ]
      },
      "put": {
        "summary": "Update peer credentials at the eMSP",
        "tags": [
          "credentials"
        ],
        "consumes": [
          "application/json"
        ],
        "produces": [
          "application/json"
        ],
        "parameters": [
          {
            "type": "string",
            "name": "X-Request-ID",
            "in": "header",
            "description": "Unique OCPI request identifier. The response echoes this value.",
            "required": true
          },
          {
            "type": "string",
            "name": "X-Correlation-ID",
            "in": "header",
            "description": "OCPI correlation identifier. The response echoes this value.",
            "required": true
          },
          {
            "name": "credentials",
            "in": "body",
            "required": true,
            "description": "Updated peer credentials",
            "schema": {
              "$ref": "#/definitions/models.OCPICredentials"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Credentials updated and token rotated",
            "schema": {
              "$ref": "#/definitions/models.OCPICredentialsReply"
            },
            "headers": {
              "X-Request-ID": {
                "type": "string",
                "description": "Echoes the X-Request-ID from the request."
              },
              "X-Correlation-ID": {
                "type": "string",
                "description": "Echoes the X-Correlation-ID from the request."
              }
            }
          },
          "400": {
            "description": "Invalid Credentials object",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "401": {
            "description": "Unknown token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "405": {
            "description": "Peer is not registered; use POST",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "502": {
            "description": "Peer endpoint discovery failed",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ]
      },
      "delete": {
        "summary": "Delete eMSP peer Credentials registration",
        "tags": [
          "credentials"
        ],
        "produces": [
          "application/json"
        ],
        "parameters": [
          {
            "type": "string",
            "name": "X-Request-ID",
            "in": "header",
            "description": "Unique OCPI request identifier. The response echoes this value.",
            "required": true
          },
          {
            "type": "string",
            "name": "X-Correlation-ID",
            "in": "header",
            "description": "OCPI correlation identifier. The response echoes this value.",
            "required": true
          }
        ],
        "responses": {
          "200": {
            "description": "Peer registration removed",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "400": {
            "description": "Invalid request headers",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          },
          "401": {
            "description": "Unknown token",
            "schema": {
              "$ref": "#/definitions/models.OCPIResponse"
            }
          }
        },
        "security": [
          {
            "TokenAuth": []
          }
        ]
      }
    }
  },
  "definitions": {
    "models.ErrorReply": {
      "type": "object",
      "properties": {
        "error": {
          "type": "string"
        }
      }
    },
    "models.EMSPReply": {
      "type": "object",
      "properties": {
        "received_from": {
          "type": "string"
        },
        "location_count": {
          "type": "integer"
        },
        "location_ids": {
          "type": "array",
          "items": {
            "type": "string"
          }
        },
        "ocpi_reply": {
          "$ref": "#/definitions/models.OCPILocationsReply"
        }
      }
    },
    "models.OCPILocationsReply": {
      "type": "object",
      "properties": {
        "status_code": {
          "type": "integer"
        },
        "status_message": {
          "type": "string"
        },
        "timestamp": {
          "type": "string"
        },
        "data": {
          "type": "array",
          "items": {
            "type": "object",
            "additionalProperties": true
          }
        }
      }
    },
    "models.OCPIVersionsReply": {
      "type": "object",
      "properties": {
        "status_code": {
          "type": "integer"
        },
        "timestamp": {
          "type": "string"
        },
        "data": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/models.OCPIVersion"
          }
        }
      }
    },
    "models.OCPIVersion": {
      "type": "object",
      "properties": {
        "version": {
          "type": "string"
        },
        "url": {
          "type": "string"
        }
      }
    },
    "models.OCPIVersionDetailsReply": {
      "type": "object",
      "properties": {
        "status_code": {
          "type": "integer"
        },
        "timestamp": {
          "type": "string"
        },
        "data": {
          "$ref": "#/definitions/models.OCPIVersionDetailsData"
        }
      }
    },
    "models.OCPIVersionDetailsData": {
      "type": "object",
      "properties": {
        "version": {
          "type": "string"
        },
        "endpoints": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/models.OCPIEndpoint"
          }
        }
      }
    },
    "models.OCPIEndpoint": {
      "type": "object",
      "properties": {
        "identifier": {
          "type": "string"
        },
        "role": {
          "type": "string"
        },
        "url": {
          "type": "string"
        }
      }
    },
    "models.OCPIResponse": {
      "type": "object",
      "properties": {
        "status_code": {
          "type": "integer"
        },
        "status_message": {
          "type": "string"
        },
        "timestamp": {
          "type": "string"
        },
        "data": {
          "type": "object",
          "additionalProperties": true
        }
      }
    },
    "models.OCPILocation": {
      "type": "object",
      "properties": {
        "country_code": {
          "type": "string"
        },
        "party_id": {
          "type": "string"
        },
        "id": {
          "type": "string"
        },
        "publish": {
          "type": "boolean"
        },
        "name": {
          "type": "string"
        },
        "address": {
          "type": "string"
        },
        "city": {
          "type": "string"
        },
        "country": {
          "type": "string"
        },
        "coordinates": {
          "$ref": "#/definitions/models.OCPICoordinates"
        },
        "time_zone": {
          "type": "string"
        },
        "evses": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/models.OCPIEVSE"
          }
        },
        "last_updated": {
          "type": "string"
        }
      }
    },
    "models.OCPICoordinates": {
      "type": "object",
      "properties": {
        "latitude": {
          "type": "string"
        },
        "longitude": {
          "type": "string"
        }
      }
    },
    "models.OCPIEVSE": {
      "type": "object",
      "properties": {
        "uid": {
          "type": "string"
        },
        "status": {
          "type": "string"
        },
        "connectors": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/models.OCPIConnector"
          }
        },
        "last_updated": {
          "type": "string"
        }
      }
    },
    "models.OCPIConnector": {
      "type": "object",
      "properties": {
        "id": {
          "type": "string"
        },
        "standard": {
          "type": "string"
        },
        "format": {
          "type": "string"
        },
        "power_type": {
          "type": "string"
        },
        "max_voltage": {
          "type": "integer"
        },
        "max_amperage": {
          "type": "integer"
        },
        "max_electric_power": {
          "type": "integer"
        },
        "last_updated": {
          "type": "string"
        }
      }
    },
    "models.OCPICredentials": {
      "type": "object",
      "required": [
        "token",
        "url",
        "roles"
      ],
      "properties": {
        "token": {
          "type": "string"
        },
        "url": {
          "type": "string"
        },
        "hub_party_id": {
          "type": "string"
        },
        "roles": {
          "type": "array",
          "items": {
            "$ref": "#/definitions/models.OCPIRole"
          }
        }
      }
    },
    "models.OCPIRole": {
      "type": "object",
      "required": [
        "role",
        "business_details",
        "party_id",
        "country_code"
      ],
      "properties": {
        "role": {
          "type": "string"
        },
        "business_details": {
          "$ref": "#/definitions/models.OCPIPartyBusinessDetails"
        },
        "party_id": {
          "type": "string"
        },
        "country_code": {
          "type": "string"
        }
      }
    },
    "models.OCPIPartyBusinessDetails": {
      "type": "object",
      "required": [
        "name"
      ],
      "properties": {
        "name": {
          "type": "string"
        },
        "website": {
          "type": "string"
        },
        "logo": {
          "$ref": "#/definitions/models.OCPIImage"
        }
      }
    },
    "models.OCPIImage": {
      "type": "object",
      "required": [
        "url",
        "category",
        "type"
      ],
      "properties": {
        "url": {
          "type": "string"
        },
        "thumbnail": {
          "type": "string"
        },
        "category": {
          "type": "string"
        },
        "type": {
          "type": "string"
        },
        "width": {
          "type": "integer"
        },
        "height": {
          "type": "integer"
        }
      }
    },
    "models.OCPICredentialsReply": {
      "type": "object",
      "properties": {
        "status_code": {
          "type": "integer"
        },
        "status_message": {
          "type": "string"
        },
        "timestamp": {
          "type": "string"
        },
        "data": {
          "$ref": "#/definitions/models.OCPICredentials"
        }
      }
    }
  }
}`

var SwaggerInfo = &swag.Spec{
	Version:          "1.0",
	Host:             "localhost:8083",
	BasePath:         "/",
	Schemes:          []string{"http"},
	Title:            "Mock eMSP API",
	Description:      `Mock eMSP with symmetric OCPI Credentials, Discovery and Locations receiver modules, all hosted by one Echo application.`,
	InfoInstanceName: "swagger",
	SwaggerTemplate:  docTemplate,
	LeftDelim:        "{{",
	RightDelim:       "}}",
}

func init() {
	swag.Register(SwaggerInfo.InstanceName(), SwaggerInfo)
}
