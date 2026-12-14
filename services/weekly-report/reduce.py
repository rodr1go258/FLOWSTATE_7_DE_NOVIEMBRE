import sys
from itertools import groupby

for team, rows in groupby((line.split() for line in sys.stdin), key=lambda row: row[0]):
    done = overdue = 0
    for _, completed_count, overdue_count in rows:
        done += int(completed_count)
        overdue += int(overdue_count)
    print(team, done, overdue, sep="\t")
