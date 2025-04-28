schema "public" {}

table "authors" {
  schema  = schema.public
  comment = "저자"

  column "id" {
    type = bigint
    null = false
    identity {
      generated = BY_DEFAULT
    }
  }
  column "name" {
    type    = varchar(100)
    null    = false
    comment = "저자 이름"
  }
  column "i18n_name" {
    type    = json
    null    = true
    comment = "언어별 저자 이름. 예를 들어, 한국어로 표시하는 경우 ko-KR 을 키로 사용"
  }
  column "author_image_url" {
    type    = varchar(255)
    null    = true
    comment = "저자 사진 URL"
  }

  primary_key {
    columns = [column.id]
  }
}

table "books" {
  schema  = schema.public
  comment = "도서 정보"

  column "id" {
    type = bigint
    null = false
    identity {
      generated = BY_DEFAULT
    }
  }
  column "title" {
    type    = varchar(100)
    null    = false
    comment = "제목"
  }
  column "title_long" {
    type    = varchar(255)
    null    = false
    comment = "긴 제목"
  }
  column "isbn10" {
    type    = varchar(10)
    null    = false
    comment = "ISBN10. ISBN이 없는 도서는 빈 문자열"
  }
  column "isbn13" {
    type    = varchar(13)
    null    = false
    comment = "ISBN13. ISBN이 없는 도서는 빈 문자열"
  }
  column "dewey_decimal" {
    type    = varchar(8)
    null    = false
    comment = "듀이 십진분류표. XXX.XXXX 형식"
  }
  column "publisher" {
    type    = varchar(40)
    null    = false
    comment = "출판사"
  }
  column "language" {
    type    = varchar(20)
    null    = false
    comment = "언어"
  }
  column "date_published" {
    type    = date
    null    = false
    comment = "출판일"
  }
  column "edition" {
    type    = varchar(20)
    null    = true
    comment = "에디션"
  }
  column "pages" {
    type    = smallint
    null    = false
    comment = "페이지"
  }
  column "dimensions" {
    type    = json
    null    = true
    comment = "length, width, height, weight"
  }
  column "overview" {
    type    = text
    null    = true
    comment = "도서 개요"
  }
  column "msrp" {
    type    = decimal(10, 2)
    null    = false
    comment = "권장 소비자 가격. Manufacturer's Suggested Retail Price"
  }
  column "cover_image_url" {
    type    = varchar(255)
    null    = true
    comment = "도서 표지 이미지 URL"
  }

  unique "book_id" {
    columns = [column.id]
  }
  index "books_title_idx" {
    columns = [column.title]
  }
  index "books_isbn13_idx" {
    columns = [column.isbn13]
  }
  index "books_date_published_idx" {
    columns = [column.date_published]
  }
}

table "book_authors" {
  schema  = schema.public
  comment = "도서-저자 매핑 테이블"

  column "author_id" {
    type = bigint
    null = false
  }
  column "book_id" {
    type = bigint
    null = false
  }

  foreign_key "author_id" {
    columns = [column.author_id]
    ref_columns = [table.authors.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }

  foreign_key "book_id" {
    columns = [column.book_id]
    ref_columns = [table.books.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }

  primary_key {
    columns = [column.book_id, column.author_id]
  }
}

table "book_graphs" {
  schema  = schema.public
  comment = "도서 연결 관계 그래프"

  column "from_book_id" {
    type    = bigint
    null    = false
    comment = "도서 ID"
  }
  column "to_book_id" {
    type    = bigint
    null    = false
    comment = "대상 도서 ID"
  }
  column "relation_type" {
    type    = smallint
    null    = false
    comment = "1: 원본, 2: 첫 에디션, 3: 번역 원서"
  }
  column "user_id" {
    type    = bigint
    null    = false
    comment = "등록한 사용자 ID"
  }
  column "created_at" {
    type = timestamptz
    null = false
  }
  column "updated_at" {
    type = timestamptz
    null = false
  }

  primary_key {
    columns = [column.from_book_id, column.to_book_id]
  }
  foreign_key "user_id" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }
  foreign_key "from_book_id" {
    columns = [column.from_book_id]
    ref_columns = [table.books.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }
  foreign_key "to_book_id" {
    columns = [column.to_book_id]
    ref_columns = [table.books.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }
  index "book_graphs_from_book_id_idx" {
    columns = [column.from_book_id]
  }
  index "book_graphs_to_book_id_idx" {
    columns = [column.to_book_id]
  }
}

table "book_lists" {
  schema  = schema.public
  comment = "사용자 정의 도서 목록"

  column "id" {
    type = bigint
    null = false
    identity {
      generated = BY_DEFAULT
    }
  }
  column "name" {
    type    = varchar(100)
    null    = false
    comment = "목록 이름"
  }
  column "user_id" {
    type    = bigint
    null    = false
    comment = "도서 목록 소유자"
  }
  column "created_at" {
    type = timestamptz
    null = false
  }
  column "updated_at" {
    type = timestamptz
    null = false
  }

  primary_key {
    columns = [column.id]
  }
  foreign_key "user_id" {
    columns = [column.user_id]
    ref_columns = [table.users.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }
  index "book_lists_user_id_idx" {
    columns = [column.user_id]
  }
}

table "book_list_books" {
  schema  = schema.public
  comment = "도서 목록과 도서 매핑"

  column "book_list_id" {
    type    = bigint
    null    = false
    comment = "도서 목록 ID"
  }
  column "book_id" {
    type    = bigint
    null    = false
    comment = "도서 ID"
  }

  primary_key {
    columns = [column.book_list_id, column.book_id]
  }
  foreign_key "book_list_id" {
    columns = [column.book_list_id]
    ref_columns = [table.book_lists.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }
  foreign_key "book_id" {
    columns = [column.book_id]
    ref_columns = [table.books.column.id]
    on_update = NO_ACTION
    on_delete = NO_ACTION
  }
}

table "book_scan" {
  schema = schema.public
  comment = "도서 스캔 정보"

  column "id" {
    type = bigint
    null = false
    identity {
      generated = BY_DEFAULT
    }
  }
  column "book_id" {
    type = bigint
    null = false
  }
  column "date_scanned" {
    type    = date
    null    = false
    comment = "스캔일자"
  }
  column "pages" {
    type    = smallint
    null    = false
    comment = "스캔 페이지"
  }
}

table "users" {
  schema  = schema.public
  comment = "사용자"

  column "id" {
    type = bigint
    null = false
    identity {
      generated = BY_DEFAULT
    }
  }
  column "name" {
    type    = varchar(30)
    null    = false
    comment = "로그인 사용자명"
  }
  column "display_name" {
    type    = varchar(30)
    null    = true
    comment = "화면에 표시할 사용자 이름"
  }
  column "created_at" {
    type = timestamptz
    null = false
  }
  column "updated_at" {
    type = timestamptz
    null = false
  }

  primary_key {
    columns = [column.id]
  }
  unique "name" {
    columns = [column.name]
  }
}

table "user_apikeys" {
  schema  = schema.public
  comment = "사용자 API Key"

  column "id" {
    type = bigint
    null = false
    identity {
      generated = BY_DEFAULT
    }
  }
  column "user_id" {
    type    = bigint
    null    = false
    comment = "사용자 ID"
  }
  column "apikey_hash" {
    type    = varchar(64)
    null    = false
    comment = "API Key 해시"
  }
  column "description" {
    type    = varchar(40)
    null    = true
    comment = "API Key 설명"
  }
  column "scopes" {
    type    = json
    null    = true
    comment = "API Key 허용 범위. 미설정시 허용하지 않음."
  }
  column "created_at" {
    type    = timestamptz
    null    = false
    comment = "API Key 생성시점"
  }
  column "expire_after" {
    type    = timestamptz
    null    = true
    comment = "API Key 만료시점"
  }

  primary_key {
    columns = [column.id]
  }
  index "user_apikeys_user_id_idx" {
    columns = [column.user_id]
  }
  unique "apikey_hash" {
    columns = [column.apikey_hash]
  }
}

table "user_passwords" {
  schema  = schema.public
  comment = "사용자 패스워드"

  column "id" {
    type = bigint
    null = false
    identity {
      generated = BY_DEFAULT
    }
  }
  column "user_id" {
    type    = bigint
    null    = false
    comment = "사용자 ID"
  }
  column "hashed_password" {
    type    = varchar(64)
    null    = false
    comment = "해시적용된 패스워드"
  }
  column "salt_hash" {
    type    = varchar(64)
    null    = false
    comment = "Salt Hash"
  }
  column "hash_algorithm" {
    type    = varchar(10)
    null    = false
    comment = "사용된 해시 알고리즘"
  }
  column "created_at" {
    type    = timestamptz
    null    = false
    comment = "패스워드 생성시점"
  }
  column "deleted_at" {
    type    = timestamptz
    null    = true
    comment = "패스워드 비활성화 시점"
  }

  primary_key {
    columns = [column.id]
  }
  unique "user_id" {
    columns = [column.user_id]
  }
}
