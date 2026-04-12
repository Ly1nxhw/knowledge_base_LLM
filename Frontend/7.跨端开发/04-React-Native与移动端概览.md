---
tags:
  - Frontend
  - React Native
  - 移动端
  - Expo
  - Flutter
aliases:
  - React Native
  - 移动端开发
  - Expo
  - Flutter对比
phase: 4
---

# 04 - React Native 与移动端概览

> **学习目标**：了解 React Native 核心概念、Expo 开发流程，以及与 Flutter 等方案的对比。

> [!info] 🔗 关联知识
> - React 基础 → [[../4.React核心/01-React哲学与JSX|JSX 组件]]
> - React Hooks → [[../4.React核心/02-Hooks核心(useState-useEffect)|useState/useEffect]]
> - Electron 对比 → [[01-Electron基础架构|桌面端]]

---

## 一、跨平台方案对比

| | React Native | Flutter | 原生开发 |
|---|-------------|---------|---------|
| 语言 | JavaScript/TypeScript | Dart | Swift/Kotlin |
| UI 渲染 | 原生组件 | 自绘引擎（Skia） | 原生组件 |
| 性能 | 接近原生 | 接近原生 | 最优 |
| 热更新 | ✅ (CodePush) | ❌ | ❌ |
| Web 复用 | React 生态复用 | Flutter Web（差异大） | 不复用 |
| 学习成本 | 低（会 React 即可） | 中等（学 Dart） | 高（两套原生） |
| 生态 | 最大 | 快速增长 | 最完善 |

---

## 二、React Native 基础

### 2.1 核心组件映射

| Web (HTML) | React Native | iOS | Android |
|-----------|-------------|-----|---------|
| `<div>` | `<View>` | UIView | android.view |
| `<p>` / `<span>` | `<Text>` | UILabel | TextView |
| `<img>` | `<Image>` | UIImageView | ImageView |
| `<input>` | `<TextInput>` | UITextField | EditText |
| `<button>` | `<Pressable>` | UIButton | Button |
| `<ul>` | `<FlatList>` | UITableView | RecyclerView |
| `<div style="scroll">` | `<ScrollView>` | UIScrollView | ScrollView |

### 2.2 样式系统

```tsx
import { StyleSheet, View, Text } from 'react-native'

function Card() {
    return (
        <View style={styles.card}>
            <Text style={styles.title}>Hello RN</Text>
            <Text style={styles.body}>React Native 使用 Flexbox 布局</Text>
        </View>
    )
}

const styles = StyleSheet.create({
    card: {
        backgroundColor: '#fff',
        borderRadius: 12,
        padding: 16,
        // RN 默认 flexDirection: 'column'（Web 默认 row）
        shadowColor: '#000',
        shadowOffset: { width: 0, height: 2 },
        shadowOpacity: 0.1,
        shadowRadius: 4,
        elevation: 3,       // Android 阴影
    },
    title: {
        fontSize: 18,
        fontWeight: 'bold',
        marginBottom: 8,
        // 注意：RN 不支持 CSS 简写，如 margin: '8px 16px'
    },
    body: {
        fontSize: 14,
        color: '#666',
    },
})
```

### 2.3 导航

```tsx
// React Navigation
import { NavigationContainer } from '@react-navigation/native'
import { createNativeStackNavigator } from '@react-navigation/native-stack'

type RootStackParamList = {
    Home: undefined
    Profile: { userId: string }
    Settings: undefined
}

const Stack = createNativeStackNavigator<RootStackParamList>()

function App() {
    return (
        <NavigationContainer>
            <Stack.Navigator initialRouteName="Home">
                <Stack.Screen name="Home" component={HomeScreen} />
                <Stack.Screen name="Profile" component={ProfileScreen} />
                <Stack.Screen name="Settings" component={SettingsScreen} />
            </Stack.Navigator>
        </NavigationContainer>
    )
}

// 使用导航
function HomeScreen({ navigation }: NativeStackScreenProps<RootStackParamList, 'Home'>) {
    return (
        <Pressable onPress={() => navigation.navigate('Profile', { userId: '123' })}>
            <Text>Go to Profile</Text>
        </Pressable>
    )
}
```

---

## 三、Expo — 推荐的开发方式

```bash
# 创建 Expo 项目
npx create-expo-app my-app -t tabs

# 开发
npx expo start

# 构建
eas build --platform ios
eas build --platform android
```

### Expo vs 裸 RN

| | Expo | 裸 React Native |
|---|------|-----------------|
| 配置 | 零配置 | 手动配置原生项目 |
| 原生模块 | 通过 Expo Modules | 手动链接 |
| 构建 | EAS Build（云端） | 本地 Xcode/Android Studio |
| OTA 更新 | EAS Update | CodePush |
| 适用 | 90% 的应用 | 需要深度原生集成 |

---

## 四、React Native vs React Web

| 方面 | React Web | React Native |
|------|----------|-------------|
| 渲染目标 | DOM | 原生组件 |
| 样式 | CSS | StyleSheet (JS 对象) |
| 布局 | CSS Flexbox | Flexbox (默认 column) |
| 动画 | CSS / framer-motion | `Animated` / `Reanimated` |
| 路由 | React Router | React Navigation |
| 列表 | `map()` + `<div>` | `FlatList`（虚拟化） |
| 触摸 | `onClick` | `onPress` (Pressable) |

---

## 五、常见面试题

### Q1: React Native 的 Bridge 是什么？

旧架构中，JS 和原生通过 JSON Bridge 异步通信。新架构（Fabric + TurboModules + JSI）用 C++ 接口直接调用，性能大幅提升。

### Q2: FlatList 和 ScrollView 的区别？

- `ScrollView`：一次渲染所有子元素，适合少量内容
- `FlatList`：虚拟化列表，只渲染可见项，适合长列表

### Q3: 什么时候不该用 React Native？

- 重度图形/游戏（用 Unity/Unreal）
- 极致性能（用原生开发）
- 深度系统集成（AR/VR、蓝牙底层）

---

## 导航

⬅️ [[03-Tauri入门(Rust替代方案)]] | ➡️ AI 工程化系列 | 🏠 [[../MOC-Frontend知识图谱|前端知识图谱]]
