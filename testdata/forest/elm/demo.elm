module Demo exposing (..)

type Color = Red | Green | Blue

add : Int -> Int -> Int
add x y = x + y

greet : String -> String
greet name = "Hello, " ++ name

apply : (Int -> Int) -> Int -> Int
apply f x = f x
