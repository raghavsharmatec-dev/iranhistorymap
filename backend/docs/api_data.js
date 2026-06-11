define({ "api": [
  {
    "type": "post",
    "url": "/api/v1/auth/forget_password",
    "title": "forget password",
    "version": "1.0.0",
    "name": "forgetPassword",
    "group": "Auth",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "email",
            "description": "<p>email address</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/auth.go",
    "groupTitle": "Auth"
  },
  {
    "type": "post",
    "url": "/api/v1/auth/forget_password",
    "title": "forget password",
    "version": "1.0.0",
    "name": "forgetPassword",
    "group": "Auth",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "email",
            "description": "<p>email address</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/mail.go",
    "groupTitle": "Auth"
  },
  {
    "type": "post",
    "url": "/api/v1/auth/login",
    "title": "login user",
    "version": "1.0.0",
    "name": "login",
    "group": "Auth",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "email",
            "description": "<p>email address</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "password",
            "description": "<p>password</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "token",
            "description": "<p>user token</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "user",
            "description": "<p>user model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/auth.go",
    "groupTitle": "Auth"
  },
  {
    "type": "post",
    "url": "/api/v1/auth/register",
    "title": "register user",
    "version": "1.0.0",
    "name": "register",
    "group": "Auth",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "firstname",
            "description": "<p>first name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "lastname",
            "description": "<p>last name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "email",
            "description": "<p>email address</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "password",
            "description": "<p>password</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "token",
            "description": "<p>user token</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "user",
            "description": "<p>user model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/auth.go",
    "groupTitle": "Auth"
  },
  {
    "type": "post",
    "url": "/api/v1/auth/reset_password",
    "title": "reset password",
    "version": "1.0.0",
    "name": "resetPassword",
    "group": "Auth",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "password",
            "description": "<p>password</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "repeat_password",
            "description": "<p>repeat password</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/auth.go",
    "groupTitle": "Auth"
  },
  {
    "type": "get",
    "url": "/api/v1/backups",
    "title": "download backup file",
    "version": "1.0.0",
    "name": "downloadBackupFile",
    "group": "Backup",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "File",
            "optional": false,
            "field": "file",
            "description": "<p>backup file</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/backup.go",
    "groupTitle": "Backup"
  },
  {
    "type": "post",
    "url": "/api/v1/comments",
    "title": "add comment",
    "version": "1.0.0",
    "name": "addComment",
    "group": "Comment",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "event_id",
            "description": "<p>event id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title",
            "description": "<p>title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description",
            "description": "<p>description</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "comment",
            "description": "<p>comment model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/comment.go",
    "groupTitle": "Comment"
  },
  {
    "type": "get",
    "url": "/api/v1/comments/:id",
    "title": "get comment",
    "version": "1.0.0",
    "name": "getComment",
    "group": "Comment",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "comment",
            "description": "<p>comment model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/comment.go",
    "groupTitle": "Comment"
  },
  {
    "type": "get",
    "url": "/api/v1/comments",
    "title": "list comments",
    "version": "1.0.0",
    "name": "listComment",
    "group": "Comment",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q",
            "description": "<p>query search</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "event",
            "description": "<p>event object id</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,title,...</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "comments",
            "description": "<p>array of comment model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/comment.go",
    "groupTitle": "Comment"
  },
  {
    "type": "delete",
    "url": "/api/v1/comments/:id",
    "title": "remove comment",
    "version": "1.0.0",
    "name": "removeComment",
    "group": "Comment",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/comment.go",
    "groupTitle": "Comment"
  },
  {
    "type": "post",
    "url": "/api/v1/events",
    "title": "add event",
    "version": "1.0.0",
    "name": "addEvent",
    "group": "Event",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title",
            "description": "<p>event title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title_eng",
            "description": "<p>english event title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "content",
            "description": "<p>event content</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "content_eng",
            "description": "<p>english event content</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "start_date",
            "description": "<p>start date (e.g. 2006.01.01 or -1200-01.01)</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "end_date",
            "description": "<p>end date (e.g. 2006.01.01 or -1200-01.01)</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "type_id",
            "description": "<p>type object id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "exactitude",
            "description": "<p>exactitude</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "color",
            "description": "<p>color</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "zoom",
            "description": "<p>zoom</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "iranica",
            "description": "<p>iranica</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "wikipedia",
            "description": "<p>wikipedia</p>"
          },
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "tag_ids",
            "description": "<p>array of tag object id</p>"
          },
          {
            "group": "Parameter",
            "type": "Boolean",
            "optional": false,
            "field": "draft",
            "description": "<p>draft</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "map",
            "description": "<p>map image url</p>"
          },
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "thumbnails",
            "description": "<p>thumbnails</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "event",
            "description": "<p>event model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/event.go",
    "groupTitle": "Event"
  },
  {
    "type": "put",
    "url": "/api/v1/events/:id",
    "title": "edit event",
    "version": "1.0.0",
    "name": "editEvent",
    "group": "Event",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title",
            "description": "<p>event title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title_eng",
            "description": "<p>english event title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "content",
            "description": "<p>event content</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "content_eng",
            "description": "<p>english event content</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "start_date",
            "description": "<p>start date (e.g. 2006.01.01 or -1200-01.01)</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "end_date",
            "description": "<p>end date (e.g. 2006.01.01 or -1200-01.01)</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "type_id",
            "description": "<p>type object id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "exactitude",
            "description": "<p>exactitude</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "color",
            "description": "<p>color</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "zoom",
            "description": "<p>zoom</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "iranica",
            "description": "<p>iranica</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "wikipedia",
            "description": "<p>wikipedia</p>"
          },
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "tag_ids",
            "description": "<p>array of tag object id</p>"
          },
          {
            "group": "Parameter",
            "type": "Boolean",
            "optional": false,
            "field": "draft",
            "description": "<p>draft</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "map",
            "description": "<p>map image url</p>"
          },
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "thumbnails",
            "description": "<p>thumbnails</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "event",
            "description": "<p>event model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/event.go",
    "groupTitle": "Event"
  },
  {
    "type": "put",
    "url": "/api/v1/events",
    "title": "find and replace events",
    "version": "1.0.0",
    "name": "findAndReplace",
    "group": "Event",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "find",
            "description": "<p>find text</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "replace",
            "description": "<p>replace text</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "start_date",
            "description": "<p>start date (e.g. 2006.01.01 or -1200-01.01)</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "end_date",
            "description": "<p>end date (e.g. 2006.01.01 or -1200-01.01)</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/event.go",
    "groupTitle": "Event"
  },
  {
    "type": "get",
    "url": "/api/v1/events/:id",
    "title": "get event",
    "version": "1.0.0",
    "name": "getEvent",
    "group": "Event",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "event",
            "description": "<p>event model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/event.go",
    "groupTitle": "Event"
  },
  {
    "type": "get",
    "url": "/api/v1/events",
    "title": "list events",
    "version": "1.0.0",
    "name": "listEvent",
    "group": "Event",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q",
            "description": "<p>query search</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q_content",
            "description": "<p>query search in event's content</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "type",
            "description": "<p>type object id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "tag",
            "description": "<p>tag object id</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,title,...</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "start_date",
            "description": "<p>start date (e.g. 2006.01.01 or -1200-01.01)</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "end_date",
            "description": "<p>end date (e.g. 2006.01.01 or -1200-01.01)</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "events",
            "description": "<p>array of event model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/event.go",
    "groupTitle": "Event"
  },
  {
    "type": "delete",
    "url": "/api/v1/events/:id",
    "title": "remove event",
    "version": "1.0.0",
    "name": "removeEvent",
    "group": "Event",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/event.go",
    "groupTitle": "Event"
  },
  {
    "type": "post",
    "url": "/api/v1/medias",
    "title": "add media",
    "version": "1.0.0",
    "name": "addMedia",
    "group": "Media",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "File",
            "optional": false,
            "field": "file",
            "description": "<p>media file</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "media",
            "description": "<p>media model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/media.go",
    "groupTitle": "Media"
  },
  {
    "type": "get",
    "url": "/api/v1/medias/:id",
    "title": "get media",
    "version": "1.0.0",
    "name": "getMedia",
    "group": "Media",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "media",
            "description": "<p>media model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/media.go",
    "groupTitle": "Media"
  },
  {
    "type": "get",
    "url": "/api/v1/medias",
    "title": "list medias",
    "version": "1.0.0",
    "name": "listMedias",
    "group": "Media",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,size,...</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "medias",
            "description": "<p>array of media model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/media.go",
    "groupTitle": "Media"
  },
  {
    "type": "delete",
    "url": "/api/v1/medias/:id",
    "title": "remove media",
    "version": "1.0.0",
    "name": "removeMedia",
    "group": "Media",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/media.go",
    "groupTitle": "Media"
  },
  {
    "type": "get",
    "url": "/api/v1/options/action",
    "title": "get action list",
    "version": "1.0.0",
    "name": "getAction",
    "group": "Option",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "option",
            "description": "<p>option model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/option.go",
    "groupTitle": "Option"
  },
  {
    "type": "get",
    "url": "/api/v1/options",
    "title": "get option",
    "version": "1.0.0",
    "name": "getOption",
    "group": "Option",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "option",
            "description": "<p>option model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/option.go",
    "groupTitle": "Option"
  },
  {
    "type": "put",
    "url": "/api/v1/options",
    "title": "set option",
    "version": "1.0.0",
    "name": "setOption",
    "group": "Option",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title",
            "description": "<p>title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description",
            "description": "<p>description</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "option",
            "description": "<p>option model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/option.go",
    "groupTitle": "Option"
  },
  {
    "type": "put",
    "url": "/api/v1/profiles",
    "title": "edit current user",
    "version": "1.0.0",
    "name": "editProfile",
    "group": "Profile",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "firstname",
            "description": "<p>first name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "lastname",
            "description": "<p>last name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "password",
            "description": "<p>password</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "thumbnail",
            "description": "<p>thumbnail</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>success message.</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "user",
            "description": "<p>user model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>api error message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/profile.go",
    "groupTitle": "Profile"
  },
  {
    "type": "get",
    "url": "/api/v1/profiles",
    "title": "get current user",
    "version": "1.0.0",
    "name": "getProfile",
    "group": "Profile",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "user",
            "description": "<p>user object</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>api error message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/profile.go",
    "groupTitle": "Profile"
  },
  {
    "type": "post",
    "url": "/api/v1/roles",
    "title": "add role",
    "version": "1.0.0",
    "name": "addRole",
    "group": "Role",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name",
            "description": "<p>role name</p>"
          },
          {
            "group": "Parameter",
            "type": "Boolean",
            "optional": false,
            "field": "super",
            "description": "<p>super admin</p>"
          },
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "actions",
            "description": "<p>array of action</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "role",
            "description": "<p>role model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/role.go",
    "groupTitle": "Role"
  },
  {
    "type": "put",
    "url": "/api/v1/roles/:id",
    "title": "edit role",
    "version": "1.0.0",
    "name": "editRole",
    "group": "Role",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name",
            "description": "<p>role name</p>"
          },
          {
            "group": "Parameter",
            "type": "Boolean",
            "optional": false,
            "field": "super",
            "description": "<p>super admin</p>"
          },
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "actions",
            "description": "<p>array of action</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "role",
            "description": "<p>role model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/role.go",
    "groupTitle": "Role"
  },
  {
    "type": "get",
    "url": "/api/v1/roles/:id",
    "title": "get role",
    "version": "1.0.0",
    "name": "getRole",
    "group": "Role",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "role",
            "description": "<p>role model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/role.go",
    "groupTitle": "Role"
  },
  {
    "type": "get",
    "url": "/api/v1/roles",
    "title": "list roles",
    "version": "1.0.0",
    "name": "listRoles",
    "group": "Role",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q",
            "description": "<p>query search</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,name,...</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "roles",
            "description": "<p>array of role model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/role.go",
    "groupTitle": "Role"
  },
  {
    "type": "delete",
    "url": "/api/v1/roles/:id",
    "title": "remove role",
    "version": "1.0.0",
    "name": "removeRole",
    "group": "Role",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/role.go",
    "groupTitle": "Role"
  },
  {
    "type": "get",
    "url": "/api/v1/settings",
    "title": "get setting",
    "version": "1.0.0",
    "name": "getSetting",
    "group": "Setting",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "setting",
            "description": "<p>setting model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/setting.go",
    "groupTitle": "Setting"
  },
  {
    "type": "put",
    "url": "/api/v1/settings",
    "title": "set setting",
    "version": "1.0.0",
    "name": "setSetting",
    "group": "Setting",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "setting",
            "description": "<p>setting model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/setting.go",
    "groupTitle": "Setting"
  },
  {
    "type": "post",
    "url": "/api/v1/stories",
    "title": "add story",
    "version": "1.0.0",
    "name": "addStory",
    "group": "Story",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "event_ids",
            "description": "<p>array of event id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title",
            "description": "<p>story title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title_eng",
            "description": "<p>english story title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description",
            "description": "<p>story description</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description_eng",
            "description": "<p>english story description</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "story",
            "description": "<p>story model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/story.go",
    "groupTitle": "Story"
  },
  {
    "type": "put",
    "url": "/api/v1/stories/:id",
    "title": "edit story",
    "version": "1.0.0",
    "name": "editStory",
    "group": "Story",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String[]",
            "optional": false,
            "field": "event_ids",
            "description": "<p>array of event id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title",
            "description": "<p>story title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "title_eng",
            "description": "<p>english story title</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description",
            "description": "<p>story description</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description_eng",
            "description": "<p>english story description</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "story",
            "description": "<p>story model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/story.go",
    "groupTitle": "Story"
  },
  {
    "type": "get",
    "url": "/api/v1/stories/:id",
    "title": "get story",
    "version": "1.0.0",
    "name": "getStory",
    "group": "Story",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "story",
            "description": "<p>story model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/story.go",
    "groupTitle": "Story"
  },
  {
    "type": "get",
    "url": "/api/v1/stories",
    "title": "list stories",
    "version": "1.0.0",
    "name": "listStories",
    "group": "Story",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q",
            "description": "<p>query search</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,title,...</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "stories",
            "description": "<p>array of story model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/story.go",
    "groupTitle": "Story"
  },
  {
    "type": "delete",
    "url": "/api/v1/stories/:id",
    "title": "remove story",
    "version": "1.0.0",
    "name": "removeStory",
    "group": "Story",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/story.go",
    "groupTitle": "Story"
  },
  {
    "type": "post",
    "url": "/api/v1/tags",
    "title": "add tag",
    "version": "1.0.0",
    "name": "addTag",
    "group": "Tag",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "parent",
            "description": "<p>parent id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name",
            "description": "<p>tag name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name_eng",
            "description": "<p>english tag name</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "tag",
            "description": "<p>tag model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/tag.go",
    "groupTitle": "Tag"
  },
  {
    "type": "put",
    "url": "/api/v1/tags/:id",
    "title": "edit tag",
    "version": "1.0.0",
    "name": "editTag",
    "group": "Tag",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "parent",
            "description": "<p>parent id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name",
            "description": "<p>tag name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name_eng",
            "description": "<p>english tag name</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "tag",
            "description": "<p>tag model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/tag.go",
    "groupTitle": "Tag"
  },
  {
    "type": "get",
    "url": "/api/v1/tags/:id",
    "title": "get tag",
    "version": "1.0.0",
    "name": "getTag",
    "group": "Tag",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "tag",
            "description": "<p>tag model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/tag.go",
    "groupTitle": "Tag"
  },
  {
    "type": "get",
    "url": "/api/v1/tags",
    "title": "list tags",
    "version": "1.0.0",
    "name": "listTags",
    "group": "Tag",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q",
            "description": "<p>query search</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,name,...</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "tags",
            "description": "<p>array of tag model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/tag.go",
    "groupTitle": "Tag"
  },
  {
    "type": "delete",
    "url": "/api/v1/tags/:id",
    "title": "remove tag",
    "version": "1.0.0",
    "name": "removeTag",
    "group": "Tag",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/tag.go",
    "groupTitle": "Tag"
  },
  {
    "type": "post",
    "url": "/api/v1/etypes",
    "title": "add event type",
    "version": "1.0.0",
    "name": "addEtype",
    "group": "Type",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "parent",
            "description": "<p>parent id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name",
            "description": "<p>event type name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name_eng",
            "description": "<p>event type english name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description",
            "description": "<p>description</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description_eng",
            "description": "<p>english description</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "icon",
            "description": "<p>icon</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "background_color",
            "description": "<p>background color</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "text_color",
            "description": "<p>text color</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "icon_dark",
            "description": "<p>icon dark</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "background_color_dark",
            "description": "<p>background color dark</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "text_color_dark",
            "description": "<p>text color dark</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "etype",
            "description": "<p>etype model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/etype.go",
    "groupTitle": "Type"
  },
  {
    "type": "put",
    "url": "/api/v1/etypes/:id",
    "title": "edit event type",
    "version": "1.0.0",
    "name": "editEtype",
    "group": "Type",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "parent",
            "description": "<p>parent id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name",
            "description": "<p>event type name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "name_eng",
            "description": "<p>event type english name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description",
            "description": "<p>description</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "description_eng",
            "description": "<p>english description</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "icon",
            "description": "<p>icon</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "background_color",
            "description": "<p>background color</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "text_color",
            "description": "<p>text color</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "icon_dark",
            "description": "<p>icon dark</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "background_color_dark",
            "description": "<p>background color dark</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "text_color_dark",
            "description": "<p>text color dark</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "etype",
            "description": "<p>etype model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/etype.go",
    "groupTitle": "Type"
  },
  {
    "type": "get",
    "url": "/api/v1/etypes/:id",
    "title": "get event type",
    "version": "1.0.0",
    "name": "getEtype",
    "group": "Type",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "etype",
            "description": "<p>etype model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/etype.go",
    "groupTitle": "Type"
  },
  {
    "type": "get",
    "url": "/api/v1/etypes",
    "title": "list event types",
    "version": "1.0.0",
    "name": "listEtypes",
    "group": "Type",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q",
            "description": "<p>query search</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,name,...</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "etypes",
            "description": "<p>array of etype model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/etype.go",
    "groupTitle": "Type"
  },
  {
    "type": "delete",
    "url": "/api/v1/etypes/:id",
    "title": "remove event types",
    "version": "1.0.0",
    "name": "removeEtype",
    "group": "Type",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/etype.go",
    "groupTitle": "Type"
  },
  {
    "type": "put",
    "url": "/api/v1/users/:id",
    "title": "edit user",
    "version": "1.0.0",
    "name": "editUser",
    "group": "User",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "role_id",
            "description": "<p>role id</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "firstname",
            "description": "<p>first name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "lastname",
            "description": "<p>last name</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "email",
            "description": "<p>email</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "thumbnail",
            "description": "<p>thumbnail</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>success message.</p>"
          },
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "user",
            "description": "<p>user model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>api error message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/user.go",
    "groupTitle": "User"
  },
  {
    "type": "get",
    "url": "/api/v1/users/:id",
    "title": "get user",
    "version": "1.0.0",
    "name": "getUser",
    "group": "User",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Object",
            "optional": false,
            "field": "user",
            "description": "<p>user model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/user.go",
    "groupTitle": "User"
  },
  {
    "type": "get",
    "url": "/api/v1/users",
    "title": "list users",
    "version": "1.0.0",
    "name": "listUsers",
    "group": "User",
    "parameter": {
      "fields": {
        "Parameter": [
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "q",
            "description": "<p>query search</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "role",
            "description": "<p>role objectID</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>list page</p>"
          },
          {
            "group": "Parameter",
            "type": "Number",
            "optional": false,
            "field": "limit",
            "description": "<p>list limit</p>"
          },
          {
            "group": "Parameter",
            "type": "String",
            "optional": false,
            "field": "sort",
            "description": "<p>sort list example -created,title,...</p>"
          }
        ]
      }
    },
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "page",
            "description": "<p>page number</p>"
          },
          {
            "group": "Success 200",
            "type": "Number",
            "optional": false,
            "field": "total_count",
            "description": "<p>total number of results</p>"
          },
          {
            "group": "Success 200",
            "type": "Object[]",
            "optional": false,
            "field": "users",
            "description": "<p>array of user model</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/user.go",
    "groupTitle": "User"
  },
  {
    "type": "delete",
    "url": "/api/v1/users/:id",
    "title": "remove user",
    "version": "1.0.0",
    "name": "removeUser",
    "group": "User",
    "success": {
      "fields": {
        "Success 200": [
          {
            "group": "Success 200",
            "type": "String",
            "optional": false,
            "field": "message",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "error": {
      "fields": {
        "Error 4xx": [
          {
            "group": "Error 4xx",
            "type": "String",
            "optional": false,
            "field": "error",
            "description": "<p>message</p>"
          }
        ]
      }
    },
    "filename": "web/v1/user.go",
    "groupTitle": "User"
  }
] });
