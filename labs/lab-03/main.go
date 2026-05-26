package main

  import "fmt"

  // TODO 1: 定義 Animal interface，要求有一個 Speak()
  //方法，回傳 string
  type Animal interface {
        Speak() string
  }

  // TODO 2: 定義 Dog struct，有一個 Name 欄位（string）
  type Dog struct {
        Name string
  }

  // TODO 3: 幫 Dog 加上 Speak() 方法（receiver
  //語法：func (d Dog) ...）
  func (d Dog) Speak() string {
        return d.Name + " says: Woof!"
  }

  // TODO 4: 定義 Cat struct，同樣有 Name 欄位
  type Cat struct {
        Name string
  }

  // TODO 5: 幫 Cat 加上 Speak() 方法
  func (c Cat) Speak() string {
        return c.Name + " says: Meow!"
  }

  // 這個函式接收 Animal interface（Dog 和 Cat
  //都可以傳進來）
  func makeNoise(a Animal) {
        fmt.Println(a.Speak())
  }

  func main() {
        // TODO 6: 建立一個 Dog，Name 為 "Rex"
        dog := Dog{"Rex"}

        // TODO 7: 建立一個 Cat，Name 為 "Whiskers"
        cat := Cat{Name: "Whiskers"}

        makeNoise(dog)
        makeNoise(cat)
  }