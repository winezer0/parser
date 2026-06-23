import Data.List (sort)
import qualified Data.Map as Map

module Demo where

data Color = Red | Green | Blue deriving (Show)

type Name = String

add :: Int -> Int -> Int
add x y = x + y

greet :: Name -> String
greet name = "Hello, " ++ name

apply :: (Int -> Int) -> Int -> Int
apply f x = f x
