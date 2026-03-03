// What the home page says about sources. agent-files.mjs reads it too, so the
// Markdown version of the page cannot drift from the visible one.
export const install = 'brew install --formula octolab/tap/indexit'

export const statusLabel = { ready: 'Works today', building: 'In development', planned: 'Planned' }

const ask = name => `https://github.com/octopot/indexit/issues/new?title=${encodeURIComponent(`source: ${name}`)}`

// In the order of the ports under the clouds.
export const surfaces = [
  { id: 'notion', name: 'Notion', holds: 'pages and databases', color: '#f2f2f2', status: 'planned', href: ask('Notion') },
  { id: 'whatsapp', name: 'WhatsApp', holds: 'chats and calls', color: '#2fe070', status: 'planned', href: ask('WhatsApp') },
  { id: 'gmail', name: 'Gmail', holds: 'mail and attachments', color: '#ff5546', status: 'planned', href: ask('Gmail') },
  { id: 'outlook', name: 'Outlook', holds: 'mail and calendar', color: '#3a9cf5', status: 'planned', href: ask('Outlook') },
  { id: 'health', name: 'Apple Health', holds: 'sleep, heart, steps', color: '#ff4d6d', status: 'building', href: 'https://github.com/octopot/indexit/issues/177' },
  { id: 'telegram', name: 'Telegram', holds: 'chats, channels, media', color: '#37b4f0', status: 'ready', href: '/guide/telegram/messages/' },
  { id: 'drive', name: 'Google Drive', holds: 'documents and files', color: '#35c26b', status: 'planned', href: ask('Google Drive') },
  { id: 'openai', name: 'ChatGPT', holds: 'conversations', color: '#b9c4d6', status: 'planned', href: ask('ChatGPT') },
  { id: 'notes', name: 'Apple Notes', holds: 'notes and folders', color: '#ffd426', status: 'ready', href: '/guide/apple/notes/' },
  { id: 'amazon', name: 'Amazon', holds: 'orders and reading', color: '#ffab2e', status: 'planned', href: ask('Amazon') },
  { id: 'calendar', name: 'Google Calendar', holds: 'events and guests', color: '#5a97ff', status: 'planned', href: ask('Google Calendar') },
  { id: 'claude', name: 'Claude', holds: 'conversations, projects', color: '#ec8a63', status: 'planned', href: ask('Claude') },
  { id: 'memos', name: 'Voice Memos', holds: 'recordings', color: '#ff5b4f', status: 'ready', href: '/guide/apple/memos/' },
  { id: 'instagram', name: 'Instagram', holds: 'photos and messages', color: '#f0468c', status: 'planned', href: ask('Instagram') },
  { id: 'reminders', name: 'Reminders', holds: 'tasks and deadlines', color: '#ff9f2e', status: 'ready', href: '/guide/apple/reminders/' },
  { id: 'onedrive', name: 'OneDrive', holds: 'files and photos', color: '#3fb6f5', status: 'planned', href: ask('OneDrive') },
]

export const surface = Object.fromEntries(surfaces.map(it => [it.id, it]))

// Questions no single app can answer.
export const stories = [
  {
    name: 'A trip', ask: 'When do I land, and how do I get in?',
    answer: [
      ['gmail', 'You land at 14:05.'], ['telegram', 'Mina is meeting you at arrivals in a white Fiat.'],
      ['notes', 'The door code is 4471.'], ['calendar', 'Dinner for four is at 19:30.'],
    ],
  },
  {
    name: 'A promise', ask: 'What exactly did we promise the client?',
    answer: [
      ['outlook', 'The signed offer has two rounds of edits.'], ['memos', 'On the call you agreed to a third.'],
      ['notion', 'The plan puts it on Tuesday.'], ['reminders', 'Your reminder to invoice it is overdue.'],
    ],
  },
  {
    name: 'A bad week', ask: 'Why was I so tired last week?',
    answer: [
      ['health', 'Four nights were under six hours.'], ['calendar', 'Each came before a call at 8:00.'],
      ['whatsapp', 'You were still answering messages at 1:20.'], ['claude', 'You were debugging with Claude until two.'],
    ],
  },
  {
    name: 'A book', ask: 'Which book did Leo recommend?',
    answer: [
      ['telegram', 'The Quiet Harbour, on March 9.'], ['amazon', 'You bought it the next morning.'],
      ['notes', 'You kept two quotes from chapter four.'], ['openai', 'Then you asked for books like it.'],
    ],
  },
]

// One command per source that works today. Apple commands run on sample data.
export const records = [
  { source: 'Telegram', hint: 'Saves a chat as JSON Lines. Needs your account.', command: 'indexit -q telegram fetch messages --dialog @example_channel --limit 100 -o ./mine/chat.jsonl' },
  { source: 'Apple Notes', hint: 'Saves a note as Markdown with its dates. Drop `--demo` for your own notes.', command: 'indexit apple notes export --demo --id n2 -o ./mine' },
  { source: 'Reminders', hint: 'Saves a task with its notes, deadline and alerts.', command: 'indexit apple reminders export --demo --id r1 -o ./mine' },
  { source: 'Voice Memos', hint: 'Saves the details of a recording. Add `--with-audio` for your own recordings.', command: 'indexit apple memos export --demo --id m1 -o ./mine' },
]

export const sliceCommand = 'indexit apple notes export --demo --folder Studio -o ./for-my-agent'
