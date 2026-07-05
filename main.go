//— Реализуйте HTTP хендлер, который в ответе возвращает какую-нибудь одну случайную заранее заготовленную фразу
// — Запустите HTTP сервер и протестируйте написанный HTTP хендлер

package main

import (
	"fmt"
	"net/http"
	"time"
)

func handler(w http.ResponseWriter, r *http.Request) { //2.Ответ на входящий запрос. 3. Содержит информацию о входящем запрсе
		fmt.Println("Начало обработки запроса:", time.Now())
	time.Sleep(5 * time.Second) // для теста лучше 5 секунд
	fmt.Println("После сна:", time.Now())
	str := "hello, world"
	b := []byte(str)     //4. Перевод строки в байты
	_, err := w.Write(b) //5. Возврат ошибки
	if err != nil {
		fmt.Println("Во время записи http ответа произошла ошибка:", err.Error())
	} else {
		fmt.Println("Я корректно обработал http запрос")
	}

}

func handlerPayCancel(w http.ResponseWriter, r *http.Request) {

	str := "Отмена оплаты"
	b := []byte(str)
	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи http ответа произошла ошибка:", err.Error())
	} else {
		fmt.Println("Я корректно отменил оплату")
	}

}

func handlerPay(w http.ResponseWriter, r *http.Request) {

	str := "Ваш платеж принят!"
	b := []byte(str)
	_, err := w.Write(b)
	if err != nil {
		fmt.Println("Во время записи http ответа произошла ошибка:", err.Error())
	} else {
		fmt.Println("Я корректно принял ваш платеж")
	}

}

func handlerQuestion(w http.ResponseWriter, r *http.Request){
	_, err:= w.Write([]byte("Ваш запрос на обработку Вашего вопроса принят, ожидайте ответа оператора"))
	if err != nil{
		fmt.Println("Возникла ошибка при обработке запроса", err.Error())
	}else{
		fmt.Println("Ваш запрос успешно обработан")
	}
	
}

func main() {
	http.HandleFunc("/default", handler) //Хэндлер - это код, который отвечает на входящий http запрос:
	//Читает его, выполняет логике и отправляет ответ
	//1. Для работы с http требуется функция HandleFunc. 6. "" - должен быть pattern путь, чтобы
	//программа понимала по какому пути делат запрос
	//Для нового хендлера должен быть свой путь
	http.HandleFunc("/pay", handlerPay)
	http.HandleFunc("/CancelPay", handlerPayCancel)

	fmt.Println("Запускаю http сервер")

	http.HandleFunc("/question", handlerQuestion)

	http.HandleFunc("/dog", handlerDog)
	http.HandleFunc("/cat", handlerCat)
	http.HandleFunc("/cow", handlerCow)

	err:=http.ListenAndServe(":90",nil)//7. Запускает http сервер и блокирует выполнение нашей программы.
	//Первый аргумент - это адрес порта для входа
	//Второй артумент пишем просто nil, т к выше делали настройку хэндлера
	if err != nil {
		fmt.Println("Произошла ошибка", err.Error())
	}

	//8. В программе Postman в строке с URL зппросом мы пишем localhost:9091/default - запрос именно на наш ПК, порт указан в
	//ListenAndServe, а через / мы указываем тип операции хэндлера

	fmt.Println("Работа http сервера завершена...")

	//9. В наших http запросах уже встроены горутины, поэтому процессы выполнения работы осуществляются параллельно 

	

}

//Вторая часть задания 


// — Напишите 3 HTTP хендлера:  
// 1. Первый хендлер будет возвращать «Я собака и я говорю „Гав“».  
// 2. Второй хендлер будет возвращать «Я кошка и я говорю „Мяу“».  
// 3. Третий хендлер будет возвращать «Я корова и я говорю „Мууу“».  

// — Каждый хендлер должен обрабатываться на своём уникальном паттерне.  
// — Запустите HTTP сервер и протестируйте написанные хендлеры.

func handlerDog(w http.ResponseWriter, r *http.Request){
	_,err:=w.Write([]byte("Я собака и я говорю „Гав“"))
	if err!=nil{
		fmt.Println("Возникла ошибка обработки данных", err.Error())
	}else{
		fmt.Println("Собака успешно дала голос")
	}
}

func handlerCat(w http.ResponseWriter, r *http.Request){
	_,err:=w.Write([]byte("Я кошка и я говорю „Мяу“"))
	if err!=nil{
		fmt.Println("Возникла ошибка обработки данных", err.Error())
	}else{
		fmt.Println("Кошка успешно дала голос")
	}
}

func handlerCow(w http.ResponseWriter, r *http.Request){
	_,err:=w.Write([]byte("Я корова и я говорю „Мууу“"))
	if err!=nil{
		fmt.Println("Возникла ошибка обработки данных", err.Error())
	}else{
		fmt.Println("Корова успешно дала голос")
	}
}


