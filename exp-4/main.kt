data class Student(val name: String, val percentage: Double)

fun main() {

    val students = listOf(
        Student("Asha", 82.5),
        Student("Ravi", 35.0),
        Student("Meena", 67.0),
        Student("John", 48.5)
    )

    // (a) Students who passed
    val passed = students.filter { it.percentage >= 40 }.map { it.name }
    println("Passed Students: $passed")

    // (b) Sort students by percentage in descending order
    val sorted = students.sortedByDescending { it.percentage }.map { it.name }
    println("Sorted Students: $sorted")

    // (c) Calculate average percentage
    val average = students.map { it.percentage }.average()
    println("Average Percentage: $average")

    // (d) Group students into Pass and Fail
    val groups = students.groupBy {
        if (it.percentage >= 40) "Pass" else "Fail"
    }

    println("Pass Students: ${groups["Pass"]?.size ?: 0}")
    println("Fail Students: ${groups["Fail"]?.size ?: 0}")
}