package main

import (
    "fmt"
    "sync"
    "time"
)

func main() {
    // Создаем WaitGroup для ожидания завершения всех горутин
    var wg sync.WaitGroup

    // Запускаем первую горутину
    wg.Add(1) // Увеличиваем счетчик ожидаемых горутин
    go printNumbers("Горутина 1", 5, &wg)

    // Запускаем вторую горутину
    wg.Add(1)
    go printNumbers("Горутина 2", 5, &wg)

    // Ожидаем завершения всех горутин
    wg.Wait()
    fmt.Println("Все горутины завершили работу")
}

// Функция для печати чисел с идентификатором горутины
func printNumbers(name string, count int, wg *sync.WaitGroup) {
    defer wg.Done() // Уменьшаем счетчик при завершении функции

    for i := 1; i <= count; i++ {
        fmt.Printf("%s: %d\n", name, i)
        time.Sleep(100 * time.Millisecond) // Имитация работы
    }
    fmt.Printf("%s завершена\n", name)
}

//передача данных через каналы
//ch := make(chan int)
//go func() {
//  ch <- 42 // Отправка в канал
//}()
//value := <-ch // Получение из канала



//ограничение кол-ва одновременно работающих горутин
//    sem := make(chan struct{}, 3) // Семафор на 3 одновременных выполнения
//  for i := 0; i < 10; i++ {
//    wg.Add(1)
//    go func(id int) {
//        defer wg.Done()
//        sem <- struct{}{}        // Занимаем слот
//        defer func() { <-sem }() // Освобождаем слот
//        
//        // Работа горутины
//        fmt.Printf("Горутина %d работает\n", id)
//    }(i)
//  }