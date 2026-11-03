module Main where

import Day03
import Parse
import qualified Data.Map as Map

main :: IO ()
main = do
  txt <- readFile "input.txt"
  inputs <- parseIO txt
  print (Map.size inputs)
  putStrLn "Day 03 2020 in Haskell"
  putStrLn "Part 1 :"
  print (part1 inputs)
  putStrLn "Part 2 :"
  print (part2 inputs)