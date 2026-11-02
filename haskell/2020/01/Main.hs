module Main where

import Day01 (part1)
import Day01 (part2)

main :: IO ()
main = do
  nums <- map read . lines <$> readFile "input.txt"
  putStrLn "Day 01 2020 in Haskell"
  putStrLn "Part 1 :"
  print (part1 nums)
  putStrLn "Part 2 :"
  print (part2 nums)