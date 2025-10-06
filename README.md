# 🎲 Texas Hold'em Poker - Unity 2D Multiplayer Game

## 🔗 Project Links

**Notion Project Homepage**: [德州麻將遊戲 - Notion](https://www.notion.so/b330500a4fa54263951300d4cd89f706)

**Documentation**:
- [📋 Task Breakdown & Planning](https://www.notion.so/283f030bec8581ea9aadf86f26471fe7) - Complete task list and progress
- [✅ Phase One Completion Report](https://www.notion.so/284f030bec85811d81b2dedd7e2b3830) - Architecture refactoring summary
- [✅ Phase One Integration Complete](https://www.notion.so/284f030bec85817f9126ebe793ccafe0) - Manager integration report
- [CLAUDE.md](./CLAUDE.md) - Claude AI development collaboration guide

---

## 📋 Description

**Texas Hold'em Poker 2D** is a multiplayer poker game built with Unity 2022.3 LTS and Go backend services. It features event-driven architecture, real-time game state synchronization, and supports up to 8 players simultaneously.

### Key Features

- 🎮 **Multiplayer**: Up to 8 players per table
- 🌐 **Network Modes**: Local network and remote play support
- ⚡ **Real-time Sync**: gRPC streaming for instant game state updates
- 🏗️ **Modern Architecture**: Separation of concerns with manager components
- 🎯 **Full Poker Logic**: Complete Texas Hold'em rules implementation
- 🔄 **Multi-table**: Concurrent game rooms support

This is an example how the game looks like:

![Game table image](./docs/overview/game-table_view_1.png)

## 🏗️ Technical Architecture

### Frontend (Unity 2022.3 LTS)
- **Language**: C#
- **Architecture**: Event-driven with manager components
  - `NetworkManager` - TCP/gRPC communication
  - `GameStateManager` - Game state and flow control
  - `UIController` - UI updates
  - `PlayerActionHandler` - Player action validation and handling
  - `GUIManager` - Scene and menu management

### Backend (Go 1.23+)
- **Architecture**: Microservices
- **API**: REST API (Port 8080) + gRPC (Port 50051)
- **Game Logic**: Texas Hold'em rules engine
- **Database**: AWS PostgreSQL (planned)
- **Cache**: Redis (planned)

### Network Protocol
- **TCP**: Traditional mode for legacy support
- **REST API**: HTTP requests for game management
- **gRPC Streaming**: Real-time game events

---

## 🚀 Getting Started

### Prerequisites
- Unity 2022.3 LTS or higher
- Go 1.23+ (for backend development)
- Git

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/[your-repo]/poker-game-unity2d.git
cd poker-game-unity2d
```

2. **Open Unity Project**
- Open Unity Hub
- Add project: `UnityProject/PokerGame`
- Open with Unity 2022.3 LTS

3. **Start Backend Server**
```bash
cd poker-backend
go run cmd/api-gateway/main.go
```

4. **Play the Game**
- In Unity Editor, open scene `Assets/Scenes/MainMenu.unity`
- Press Play
- Configure server IP and join/create a game

---

## ✅ Development Status

### Phase One: Code Quality & Refactoring ✅ (Completed 2025-10-06)

**Completed Tasks** (9/9):
- ✅ Thread management improvements
- ✅ Removed blocking Thread.Sleep calls
- ✅ Input validation for bet amounts
- ✅ Fixed empty catch blocks
- ✅ Code comment cleanup
- ✅ Network communication refactoring (NetworkManager)
- ✅ Table.cs responsibility separation (3 new managers)
- ✅ ESC key behavior improvements
- ✅ Manager components integration

**Impact**:
- Created 4 manager components (1,038 lines)
- Reduced button handlers by 31 lines (32%)
- Event-driven architecture with 13 event subscriptions
- Zero direct state manipulation in Table.cs

### Phase Two: Feature Enhancements ⏳ (Planned)

**Upcoming Features**:
- 🔴 **Task 2.1**: Disconnect/Reconnect mechanism (High priority)
- 🟠 **Task 2.2**: Info message system
- 🟡 **Task 2.3**: Round information display improvements

---

## 📚 Documentation

- **[CLAUDE.md](./CLAUDE.md)** - Complete development guide for AI collaboration
- **[poker-project-tasks-breakdown.md](./poker-project-tasks-breakdown.md)** - Detailed task breakdown
- **[Notion Project Hub](https://www.notion.so/b330500a4fa54263951300d4cd89f706)** - Centralized project management

---

## 🤝 Contributing

This project is primarily developed with AI assistance using Claude Code. For detailed development guidelines, see [CLAUDE.md](./CLAUDE.md).

### Git Workflow

```
main                  - Production releases
  ├── dev             - Development branch (current)
  │   ├── feature/*   - New features
  │   ├── fix/*       - Bug fixes
  │   └── refactor/*  - Refactoring work
  └── release/*       - Release branches
```

### Commit Message Format

```
<type>(<scope>): <subject>

Examples:
- feat(network): add disconnect detection
- fix(table): fix bet validation logic
- refactor(ui): extract UI controller component
```

---

## 📄 License

[To be specified]

---

## 🎯 Future Roadmap

### Short-term (1-2 weeks)
- [ ] Unity Editor testing for integrated features
- [ ] Implement pause menu UI
- [ ] Add visual exit confirmation dialog
- [ ] Write unit tests for managers

### Mid-term (3-4 weeks)
- [ ] Object pooling system (cards, chips)
- [ ] Sound effects and animations
- [ ] Performance optimization
- [ ] Multi-language support (i18n)

### Long-term (1-2 months)
- [ ] PostgreSQL data persistence
- [ ] Redis state caching
- [ ] User authentication system
- [ ] Game replay functionality
- [ ] AI bot players

---

**Last Updated**: 2025-10-06
**Current Version**: Unity 2022.3 LTS + Go 1.23+
**Project Status**: Phase One Complete ✅ | Phase Two Starting ⏳

🤖 Generated with [Claude Code](https://claude.com/claude-code)