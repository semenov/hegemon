#!/usr/bin/env python3
"""What the stand-in agents (claude-mock.py) do for AllTasks/testNew, after stage-tasks.py: tools/stage-new-task.py <dir>. In meds a task is made of
whatever is written, after a few seconds; in hegemon there's only an answer."""
import json, sys
projects = sys.argv[1] + '/projects/'
add = "hegemon task add --by-hand --title 'Забор у дома' <<'EOF'\nПочинить забор у дома.\nEOF"
for name, steps in (('meds', [{'sleep': 5}, {'cmd': add}, {'say': 'Добавил задачу.'}]), ('hegemon', [{'sleep': 3}, {'say': 'Здесь приложение для чатов.'}])):
    json.dump(steps, open(projects + name + '/claude-mock.json', 'w'), ensure_ascii=False)
