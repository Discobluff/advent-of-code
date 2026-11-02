module Main where

import Day02 (part1)
import Day02 (part2)
import Day02

import Parse

main :: IO ()
main = do
  txt <- readFile "input.txt"
  inputs <- either (fail . show) pure (parse txt)
  putStrLn "Day 02 2020 in Haskell"
  putStrLn "Part 1 :"
  print (part1 inputs)
  putStrLn "Part 2 :"
  print (part2 inputs)