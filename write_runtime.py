import os
B = '/Users/peiyu/ws/go/agent-architecture/internal/api'
def w(name, content):
    with open(os.path.join(B, name), 'w') as f: f.write(content)
    print('wrote', name)
