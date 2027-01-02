# Changelog

Each release shows its section here, and the build takes it from here.

## 0.1.11

- **You see an update coming:** the icon beside Settings turns while the app looks for one, has a ring while it is downloaded, and a tick when it is ready. Click it to check or to restart.

## 0.1.10

- **The app for Windows is about 80 MB smaller** on the disk. Headers and libraries of Windows that hardly anybody uses are left out. `windows.h`, windows and buttons, drawing, sound and the
  network are still there.

## 0.1.9

- **On Windows the app needs nothing else any more.** The compiler and the tools are in it. There is nothing to set up, no question for an administrator and no restart, and WSL is not
  used. Mistakes with memory, memory that was never freed and threads that get in each other's way are found as on Linux, and the lessons about processes, signals and sockets run too.
- **The terminal on Windows** has the compiler, make, CMake and the debugger lldb.
- If you set up the Linux system of version 0.1.8, it is not used any more. Removing the app removes it, or type `wsl --unregister LowLevelLearning`.

## 0.1.8

- **The line under the message box** says that the tutor can be wrong.
- **Updates need no token any more.** A token that was saved for them is deleted.
- **The tutors have plain icons** in place of logos.
- **The app runs on Windows.** One line in PowerShell installs it, and it updates itself. Programs run in a small Linux system of the app's own, which the app sets up
  when you press a button, so every lesson works there as on Linux. Your own Linux systems are not touched. Calls and the local tutor do not work there yet.
- **The window fits the screen** when the app opens for the first time, also a small one.
- **The app has its own icon.**
- **Packages** for Ubuntu and Debian (`.deb`), Fedora and openSUSE (`.rpm`), and Arch and CachyOS (`.pkg.tar.zst`), which bring the compiler and the other tools along. Such a copy
  cannot update itself, and says when there is a newer version.
- **Programs run with every GCC from 13 to 16.** With the newest one, as in Arch, nothing could be compiled before.
- **What is missing is said with the command that helps,** for apt, pacman and dnf. Without a tutor the app says that the lessons work all the same, and where to set one up.
- **Free software:** the app is under the AGPL-3.0, the lessons under CC BY-SA 4.0, and the programs in them are yours to use as you like.
- **The app runs on the Mac,** with macOS 14 and newer and Apple's compiler. The line for the terminal that installs it is the same as on Linux. The lessons say what is different there.
- **Made by others:** the settings name everybody whose work is in the app, with their licences. Beside each download stands who made it.

## 0.1.7

- **The local tutor thinks before it answers.** That takes a few seconds and makes it right more often. Beside the models in the list you can switch it off, for each
  conversation. In a call it never does, so you do not wait.
- **The local tutor keeps to its rules better,** answers every question in a call, and copes with long conversations.
- **Its download** goes on where it was when the connection breaks, and the tutor starts by itself once everything is here. While it gets ready, the chat says what it is doing.
- **Your own model server** can be the local tutor: give its address in the settings. The list shows its model's name and how long it can think.
- **It needs 26 GB** of a graphics card, and no longer 28.

## 0.1.6

- **Another effort counts at once** and costs next to nothing: the tutor keeps what it has read, also when a call begins and ends. The keys for it say what they
  set, and a long wait for an answer says that it is still thinking.
- **A loop that never ends** after you typed something is no longer taken for a program that waits for you.
- **Code copied from a web page** can have spaces that the compiler does not know. The app says so now.
- **Your work is safe** also when another program looks into the app's database while the app is open.

## 0.1.5

- **Effort.** Choose how long Claude thinks before it answers, for each conversation, beside the models in the list. Ctrl Shift E goes there, and Ctrl Shift with
  a full stop or a comma asks for more or less at once.

## 0.1.4

- **A new conversation** has the cursor in its message box, so you can type at once.

## 0.1.3

- **Every conversation has its own tutor.** Switch the model at the message box, also in the middle: the new one is told what was said before, and the
  conversation shows where you switched.
- **A list to pick from,** with the tutors at the side, a search, favourites and keys.
- **What leaves the computer is said before you send it,** also when a conversation goes from the local tutor to Claude.

## 0.1.2

- **A conversation you delete** goes from this computer completely, also from the app's older copies.

## 0.1.1

- **A passed check** is shown whole at every size of its panel, and a failed one says first which check it was.
- **Numbers have a colour of their own** in the day themes.
- **Memories about you** are in plain words, and stand apart from those about the app.
- **Home** shows each mark once.
- **Conversations** that begin at a failed check are named after the lesson and the mistake.
- **Night themes** tell numbers, constants and escapes apart.
- Low panels keep what matters in sight, windows show that there is more below, and the history no longer changes its size.

## 0.1.0

The first version.

- **89 lessons in C and C++,** from the first program to upper-intermediate, with a tick for each language.
- **Programs run inside the app,** with sanitizers on, so a memory bug shows where it happened.
- **A tutor that sees your code** and gives one hint at a time, in writing or in a call.
- **Panels where you want them.** Drag the lesson, the code, the chat, the terminal and the checks to any side, or choose an arrangement in the settings.
- **Eight themes,** and your own.
- **Every version of your code is kept,** with what changed in words, and can be brought back. So is every version of a memory.
- **Your progress over time:** the days you learned, and what took the longest.
- **Help while you type,** as a download of 118 MB: mistakes are underlined before you press Run.
- **Look again.** Some days after a lesson is finished, a few of its questions come back, so that it stays.
- **Updates by itself.** The app looks for a new version, downloads it, and starts again as the new one when you say so.
