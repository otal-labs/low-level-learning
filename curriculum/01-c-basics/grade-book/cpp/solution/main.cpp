#include <array>
#include <format>
#include <iostream>
#include <string>
#include <vector>

struct Student {
    std::string name;
    std::array<int, 3> marks{};
};

bool marks_valid(const Student& student) {
    for (int mark : student.marks) {
        if (mark < 0 || mark > 100) {
            return false;
        }
    }
    return true;
}

std::vector<Student> read_students() {
    std::vector<Student> students;
    Student next;
    while (std::cin >> next.name >> next.marks[0] >> next.marks[1] >> next.marks[2]) {
        if (marks_valid(next)) {
            students.push_back(next);
        } else {
            std::cout << std::format("Skipped {}\n", next.name);
        }
    }
    return students;
}

double average(const Student& student) {
    int total = 0;
    for (int mark : student.marks) {
        total += mark;
    }
    return static_cast<double>(total) / student.marks.size();
}

char grade(double average) {
    if (average >= 85) {
        return 'A';
    }
    if (average >= 70) {
        return 'B';
    }
    if (average >= 50) {
        return 'C';
    }
    return 'F';
}

int main() {
    const std::vector<Student> students = read_students();
    if (students.empty()) {
        std::cout << "No students\n";
        return 0;
    }

    Student best = students[0];
    int passed = 0;
    double sum = 0;
    for (const Student& student : students) {
        const double mine = average(student);
        std::cout << std::format("{:<12}{:>6.1f} {}\n", student.name, mine, grade(mine));
        sum += mine;
        if (grade(mine) != 'F') {
            ++passed;
        }
        if (mine > average(best)) {
            best = student;
        }
    }
    std::cout << std::format("Class average: {:.1f}\n", sum / students.size());
    std::cout << std::format("Best: {}\n", best.name);
    std::cout << std::format("Passed: {} of {}\n", passed, students.size());
}
