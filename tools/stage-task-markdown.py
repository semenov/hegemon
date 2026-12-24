"""After stage-tasks.py, the scratch server stopped: hegemon's chat gets tasks whose texts are Markdown, one open, one
to be started (a sleeping `claude`), one done, and one typed by the user. python3 tools/stage-task-markdown.py $S; then
HegemonUITests/TaskMarkdown."""
import json,sys,time
S=sys.argv[1]+'/state/tasks/'; now=int(time.time()*1000); m=60000
text='''## Что нужно
На странице задачи текст показывается **без разметки**: видны `**` и дефисы, см. hgm-m2xf7c и `hgm-r4wq8n`.

- Текст: `ios/Hegemon/Views/TaskList.swift:517`, обычный `LinkedText`
- Отчёт и вопрос *показываются* правильно
  - и вложенный пункт
* [сайт](https://example.com) и [план](plan.md)

1. Проверить карточки
2. Проверить историю

```swift
let a = MD.plain(text) // **не жирный**
```

> Слова пользователя: «не парсится что ли?»

| Где | Как |
|---|---|
| Карточка | `plain` |

Первая строка
вторая строка с новой строки'''
def task(key,order,title,text,ev=[],**k):
    k={'status':'new',**k}
    json.dump(dict(id='T-'+key,key='hgm-'+key,title=title,text=text,auto=False,created=now-9*m,project='hegemon',order=order,updated=now,
        events=[dict(at=now-9*m,kind='added')]+ev,**k),open(S+'hgm-'+key+'.json','w'),ensure_ascii=False)
e=lambda age,kind,text='': dict(at=now-age*m,kind=kind,text=text)
task('mdaaaa',-4,'Markdown open',text,by='chat')
task('mdbbbb',-3,'Markdown running',text,[e(8,'step','Нашёл **причину** в `TaskCard.swift`')],by='claude',go=True)
task('mdcccc',-2,'Typed by the user','Мои слова: 2*3*4, __init__ и `код`\n\n\n- как набрал\n    с отступом\n# не заголовок')
task('mddddd',-1,'',text,by='chat')
task('mdeeee',-1,'Markdown done',text,[e(5,'asked','Делать **так**?\n\n- `да`\n- нет'),e(4,'answered','Да, 2*3*4\n- и `это`'),e(1,'done','Готово')],
    by='codex',status='done',done=now-m,result='## Итог\n**Готово**, проверил:\n\n- карточки\n- `историю`')
