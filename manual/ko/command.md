# lunokod 명령어

모든 일은 앱에서 할 수 있어요. 여기 있는 명령어는 컴퓨터 터미널에서 하는 편이 더 빠를 때, 그리고 직접 만든 스크립트에서 쓰기 위한 것이에요.

터미널에 ‘command not found’가 나오면 `lunokod` 대신 `~/.local/bin/lunokod`을 입력하세요.

명령을 실행하기 전에 무슨 일을 하는지 보려면 `--help`를 붙이세요. `lunokod backup --help`는 설명만 보여 주고 아무것도 바꾸지 않아요.

## 기기

| 명령어 | 하는 일 |
| --- | --- |
| `lunokod pair` | 기기를 연결할 코드 표시 |
| `lunokod devices` | 연결된 기기 목록 표시 |
| `lunokod devices revoke <name>` | 기기 하나의 연결 해제 |
| `lunokod login`, `lunokod logout` | 이 컴퓨터를 이메일로 로그인, 로그아웃 |

## 프로젝트

| 명령어 | 하는 일 |
| --- | --- |
| `lunokod projects` | 프로젝트 목록 표시 |
| `lunokod add` | 어디에 있든 현재 폴더를 프로젝트로 추가 |

## 프로그램

| 명령어 | 하는 일 |
| --- | --- |
| `lunokod status` | 실행 중인지, 무엇을 하고 있는지 표시 |
| `lunokod restart` | 다시 시작. 끊긴 일은 자동으로 이어짐 |
| `lunokod update` | 새 버전을 지금 설치 |
| `lunokod log` | 로그 위치 표시 |
| `lunokod backup` | 매일 만드는 채팅과 작업의 백업. 지금 하나 만들거나 백업에서 복구 |
| `lunokod uninstall` | 프로그램 삭제. 프로젝트는 그대로 남음 |

## 스크립트에서 쓰기

스크립트에서 프로젝트 채팅에 소식을 전하거나 작업을 맡길 수 있어요.

```sh
echo "야간 백업에 실패했어요" | lunokod send shop --from "백업"
```

`shop`은 프로젝트이고, `--from`은 채팅에 표시될 이름이에요. `--task "백업 고치기"`를 붙이면 보낸 내용이 작업이 돼요. 나머지 옵션은 `lunokod send --help`에서 볼 수 있어요.

> **에이전트도 이 명령어를 써요.** 에이전트는 작업, 시크릿, 사이트를 다룰 때 `lunokod`을 호출해요. 앱과 함께 일하는 방식이니, 그 명령어들을 직접 쓸 일은 없어요.
